package v1

import "encoding/json"

// WSFrameType 定义 WebSocket IM 全部合法信令类型，必须与 contracts/ws_im_v1.md 严格一致。
type WSFrameType string

const (
	WSFramePing             WSFrameType = "ping"
	WSFramePong             WSFrameType = "pong"
	WSFrameMsgSend          WSFrameType = "msg_send"
	WSFrameMsgAck           WSFrameType = "msg_ack"
	WSFrameMsgDeliver       WSFrameType = "msg_deliver"
	WSFrameMsgRead          WSFrameType = "msg_read"
	WSFrameBlacklistBlocked WSFrameType = "blacklist_blocked"
	WSFrameKickOffline      WSFrameType = "kick_offline"
	WSFrameSystemNotice     WSFrameType = "system_notice"
)

// WSFrame 是所有 WebSocket 上行/下行消息的统一信封。
type WSFrame struct {
	Type WSFrameType     `json:"type" dc:"帧类型"`
	Seq  string          `json:"seq,omitempty" dc:"客户端消息幂等序列号"`
	Ts   int64           `json:"ts" dc:"毫秒时间戳"`
	Data json.RawMessage `json:"data" dc:"具体帧载荷"`
}

// WSPingData is the empty client heartbeat payload.
type WSPingData struct{}

type WSPongData struct {
	ServerTs int64 `json:"serverTs"`
}

type WSMsgSendData struct {
	ClientMsgID string `json:"clientMsgId"`
	ToUserID    int64  `json:"toUserId"`
	MsgType     string `json:"msgType"` // text
	Content     string `json:"content"`
}

type WSMsgAckData struct {
	ClientMsgID string `json:"clientMsgId"`
	MsgID       int64  `json:"msgId,omitempty"`
	ConvID      string `json:"convId,omitempty"`
	Accepted    bool   `json:"accepted"`
	Code        int    `json:"code"`
	Reason      string `json:"reason,omitempty"`
}

type WSMsgDeliverData struct {
	MsgID      int64  `json:"msgId"`
	ConvID     string `json:"convId"`
	FromUserID int64  `json:"fromUserId"`
	ToUserID   int64  `json:"toUserId"`
	MsgType    string `json:"msgType"`
	Content    string `json:"content"`
	SentAt     int64  `json:"sentAt"`
}

type WSMsgReadData struct {
	PeerUserID    int64 `json:"peerUserId"`
	LastReadMsgID int64 `json:"lastReadMsgId"`
}

type WSBlacklistBlockedData struct {
	ClientMsgID string `json:"clientMsgId"`
	ToUserID    int64  `json:"toUserId"`
	Code        int    `json:"code"`
	Message     string `json:"message"`
}

type WSKickOfflineData struct {
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

type WSSystemNoticeData struct {
	Category    string `json:"category"` // like / system
	UnreadCount int    `json:"unreadCount"`
	Title       string `json:"title"`
}
