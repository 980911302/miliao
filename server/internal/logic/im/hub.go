package im

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gorilla/websocket"

	v1 "server/api/im/v1"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
)

// ConvID produces a canonical deterministic 1v1 conversation identifier ("min_max").
func ConvID(a, b int64) string {
	if a < b {
		return fmt.Sprintf("%d_%d", a, b)
	}
	return fmt.Sprintf("%d_%d", b, a)
}

type wsClient struct {
	userID   int64
	deviceID string
	conn     *websocket.Conn
	writeMu  sync.Mutex
}

func (c *wsClient) sendFrame(frameType v1.WSFrameType, seq string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	frame := v1.WSFrame{
		Type: frameType,
		Seq:  seq,
		Ts:   time.Now().UnixMilli(),
		Data: raw,
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return c.conn.WriteJSON(frame)
}

type Hub struct {
	mu      sync.RWMutex
	clients map[int64]*wsClient
}

var DefaultHub = &Hub{
	clients: make(map[int64]*wsClient),
}

func (h *Hub) register(c *wsClient) *wsClient {
	h.mu.Lock()
	prev := h.clients[c.userID]
	h.clients[c.userID] = c
	h.mu.Unlock()
	return prev
}

func (h *Hub) unregister(c *wsClient) {
	h.mu.Lock()
	if cur, ok := h.clients[c.userID]; ok && cur == c {
		delete(h.clients, c.userID)
	}
	h.mu.Unlock()
}

func (h *Hub) IsOnline(userID int64) bool {
	h.mu.RLock()
	_, ok := h.clients[userID]
	h.mu.RUnlock()
	return ok
}

func (h *Hub) deliver(userID int64, frameType v1.WSFrameType, seq string, payload any) bool {
	h.mu.RLock()
	c := h.clients[userID]
	h.mu.RUnlock()
	if c == nil {
		return false
	}
	if err := c.sendFrame(frameType, seq, payload); err != nil {
		h.unregister(c)
		return false
	}
	return true
}

// KickUser pushes a kick_offline frame and closes the user's active WebSocket session.
func (h *Hub) KickUser(userID int64, reason, message string) {
	h.mu.Lock()
	c := h.clients[userID]
	if c != nil {
		delete(h.clients, userID)
	}
	h.mu.Unlock()
	if c != nil {
		_ = c.sendFrame(v1.WSFrameKickOffline, "", v1.WSKickOfflineData{
			Reason:  reason,
			Message: message,
		})
		_ = c.conn.Close()
	}
}

// ServeConn handles an authenticated WebSocket IM connection until disconnect or kick.
func (h *Hub) ServeConn(ctx context.Context, p identity.Principal, conn *websocket.Conn) {
	client := &wsClient{userID: p.ID, deviceID: p.DeviceID, conn: conn}
	if prev := h.register(client); prev != nil {
		_ = prev.sendFrame(v1.WSFrameKickOffline, "", v1.WSKickOfflineData{
			Reason:  "RECONNECTED",
			Message: "你的账号在其它设备或窗口重新连接",
		})
		_ = prev.conn.Close()
	}
	defer func() {
		h.unregister(client)
		_ = conn.Close()
	}()

	_, _ = g.Redis().Do(ctx, "SET", fmt.Sprintf("miliao:online:%d", p.ID), "1", "EX", 300)

	for {
		_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		var frame v1.WSFrame
		if err := conn.ReadJSON(&frame); err != nil {
			return
		}
		_, _ = g.Redis().Do(ctx, "SET", fmt.Sprintf("miliao:online:%d", p.ID), "1", "EX", 300)

		switch frame.Type {
		case v1.WSFramePing:
			_ = client.sendFrame(v1.WSFramePong, frame.Seq, v1.WSPongData{
				ServerTs: time.Now().UnixMilli(),
			})
		case v1.WSFrameMsgRead:
			var d v1.WSMsgReadData
			if err := json.Unmarshal(frame.Data, &d); err == nil && d.PeerUserID > 0 && d.LastReadMsgID > 0 {
				_, _ = g.DB().Ctx(ctx).Exec(ctx, `
					UPDATE im_conversations
					SET last_read_message_id = GREATEST(COALESCE(last_read_message_id, 0), $1),
					    unread_count = 0,
					    updated_at = now()
					WHERE user_id = $2 AND peer_user_id = $3
				`, d.LastReadMsgID, p.ID, d.PeerUserID)
			}
		case v1.WSFrameMsgSend:
			h.handleMsgSend(ctx, client, frame)
		}
	}
}

func (h *Hub) handleMsgSend(ctx context.Context, sender *wsClient, frame v1.WSFrame) {
	var data v1.WSMsgSendData
	if err := json.Unmarshal(frame.Data, &data); err != nil {
		_ = sender.sendFrame(v1.WSFrameMsgAck, frame.Seq, v1.WSMsgAckData{
			Accepted: false,
			Code:     consts.ErrInvalidParam.Code(),
			Reason:   consts.ErrInvalidParam.Message(),
		})
		return
	}
	if strings.TrimSpace(data.ClientMsgID) == "" || data.ToUserID <= 0 || data.ToUserID == sender.userID || data.MsgType != "text" || strings.TrimSpace(data.Content) == "" {
		_ = sender.sendFrame(v1.WSFrameMsgAck, frame.Seq, v1.WSMsgAckData{
			ClientMsgID: data.ClientMsgID,
			Accepted:    false,
			Code:        consts.ErrInvalidParam.Code(),
			Reason:      consts.ErrInvalidParam.Message(),
		})
		return
	}

	// 每次发送校验发送方与设备状态、接收方状态
	var senderUser, peerUser *entity.Users
	_ = dao.Users.Ctx(ctx).Where("id", sender.userID).Scan(&senderUser)
	if senderUser == nil || senderUser.Status != "active" {
		h.KickUser(sender.userID, "ACCOUNT_DISABLED", consts.ErrAccountDisabled.Message())
		return
	}
	if sender.deviceID != "" {
		if cnt, _ := dao.BannedDevices.Ctx(ctx).Where("device_id", sender.deviceID).Count(); cnt > 0 {
			h.KickUser(sender.userID, "DEVICE_BANNED", consts.ErrDeviceBanned.Message())
			return
		}
	}
	_ = dao.Users.Ctx(ctx).Where("id", data.ToUserID).Scan(&peerUser)
	if peerUser == nil || peerUser.Status != "active" {
		_ = sender.sendFrame(v1.WSFrameMsgAck, frame.Seq, v1.WSMsgAckData{
			ClientMsgID: data.ClientMsgID,
			Accepted:    false,
			Code:        consts.ErrNotFound.Code(),
			Reason:      consts.ErrNotFound.Message(),
		})
		return
	}

	// 实时双向黑名单校验（必避旧版坑 #3）
	byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, sender.userID, data.ToUserID)
	if err != nil {
		_ = sender.sendFrame(v1.WSFrameMsgAck, frame.Seq, v1.WSMsgAckData{
			ClientMsgID: data.ClientMsgID,
			Accepted:    false,
			Code:        consts.ErrInternal.Code(),
			Reason:      consts.ErrInternal.Message(),
		})
		return
	}
	if byPeer {
		_ = sender.sendFrame(v1.WSFrameBlacklistBlocked, frame.Seq, v1.WSBlacklistBlockedData{
			ClientMsgID: data.ClientMsgID,
			ToUserID:    data.ToUserID,
			Code:        consts.ErrBlockedByPeer.Code(),
			Message:     consts.ErrBlockedByPeer.Message(),
		})
		_ = sender.sendFrame(v1.WSFrameMsgAck, frame.Seq, v1.WSMsgAckData{
			ClientMsgID: data.ClientMsgID,
			Accepted:    false,
			Code:        consts.ErrBlockedByPeer.Code(),
			Reason:      consts.ErrBlockedByPeer.Message(),
		})
		return
	}
	if byMe {
		_ = sender.sendFrame(v1.WSFrameMsgAck, frame.Seq, v1.WSMsgAckData{
			ClientMsgID: data.ClientMsgID,
			Accepted:    false,
			Code:        consts.ErrInBlacklist.Code(),
			Reason:      consts.ErrInBlacklist.Message(),
		})
		return
	}

	filtered, err := configcenter.FilterText(ctx, data.Content)
	if err != nil {
		filtered = data.Content
	}
	convID := ConvID(sender.userID, data.ToUserID)

	var (
		msgID      int64
		sentAt     int64
		wasNew     bool
		finalText  = filtered
	)
	err = g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		rows, e := tx.GetAll(`
			INSERT INTO im_messages(conv_id, from_user_id, to_user_id, client_msg_id, msg_type, content)
			VALUES($1,$2,$3,$4,'text',$5)
			ON CONFLICT (from_user_id, client_msg_id) DO NOTHING
			RETURNING id, content, created_at
		`, convID, sender.userID, data.ToUserID, data.ClientMsgID, filtered)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			wasNew = true
			msgID = rows[0]["id"].Int64()
			finalText = rows[0]["content"].String()
			sentAt = rows[0]["created_at"].GTime().Unix()
		} else {
			var existing *entity.ImMessages
			if e = dao.ImMessages.Ctx(txCtx).Where("from_user_id", sender.userID).Where("client_msg_id", data.ClientMsgID).Scan(&existing); e != nil {
				return e
			}
			if existing != nil {
				msgID = existing.Id
				finalText = existing.Content
				if existing.CreatedAt != nil {
					sentAt = existing.CreatedAt.Unix()
				}
			}
		}

		if wasNew && msgID > 0 {
			if _, e = tx.Exec(`
				INSERT INTO im_conversations(user_id, peer_user_id, last_message_id, unread_count, deleted_at)
				VALUES($1,$2,$3,0,NULL)
				ON CONFLICT (user_id, peer_user_id)
				DO UPDATE SET last_message_id=$3, deleted_at=NULL, updated_at=now()
			`, sender.userID, data.ToUserID, msgID); e != nil {
				return e
			}
			if _, e = tx.Exec(`
				INSERT INTO im_conversations(user_id, peer_user_id, last_message_id, unread_count, deleted_at)
				VALUES($1,$2,$3,1,NULL)
				ON CONFLICT (user_id, peer_user_id)
				DO UPDATE SET last_message_id=$3, unread_count=im_conversations.unread_count+1, deleted_at=NULL, updated_at=now()
			`, data.ToUserID, sender.userID, msgID); e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		_ = sender.sendFrame(v1.WSFrameMsgAck, frame.Seq, v1.WSMsgAckData{
			ClientMsgID: data.ClientMsgID,
			Accepted:    false,
			Code:        consts.ErrInternal.Code(),
			Reason:      consts.ErrInternal.Message(),
		})
		return
	}

	_ = sender.sendFrame(v1.WSFrameMsgAck, frame.Seq, v1.WSMsgAckData{
		ClientMsgID: data.ClientMsgID,
		MsgID:       msgID,
		ConvID:      convID,
		Accepted:    true,
		Code:        0,
	})

	if !wasNew {
		return
	}

	delivered := h.deliver(data.ToUserID, v1.WSFrameMsgDeliver, "", v1.WSMsgDeliverData{
		MsgID:      msgID,
		ConvID:     convID,
		FromUserID: sender.userID,
		ToUserID:   data.ToUserID,
		MsgType:    "text",
		Content:    finalText,
		SentAt:     sentAt,
	})
	if !delivered {
		fromID, toID := sender.userID, data.ToUserID
		go func() {
			pushCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			h.pushOffline(pushCtx, fromID, toID, convID, msgID, finalText)
		}()
	}
}

func (h *Hub) pushOffline(ctx context.Context, fromUserID, toUserID int64, convID string, msgID int64, content string) {
	pushSender, err := providers.NewPushSender()
	if err != nil {
		return
	}
	var devices []entity.UserDevices
	if err = dao.UserDevices.Ctx(ctx).Where("user_id", toUserID).Where("push_token <> ''").Scan(&devices); err != nil || len(devices) == 0 {
		return
	}
	tokens := make([]string, 0, len(devices))
	for _, d := range devices {
		if d.PushToken != "" {
			tokens = append(tokens, d.PushToken)
		}
	}
	if len(tokens) == 0 {
		return
	}
	nickVal, _ := dao.UserProfiles.Ctx(ctx).Where("user_id", fromUserID).Value("nickname")
	title := nickVal.String()
	if title == "" {
		title = "新私信"
	}
	_ = pushSender.SendOfflineMessage(ctx, toUserID, tokens, title, content, map[string]string{
		"convId":     convID,
		"fromUserId": fmt.Sprintf("%d", fromUserID),
		"msgId":      fmt.Sprintf("%d", msgID),
	})
}
