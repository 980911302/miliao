package im

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "server/api/im/v1"
	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/service"
)

type sIm struct{}

func init() { service.RegisterIm(&sIm{}) }

func storageOrNil() providers.ObjectStorage {
	s, err := providers.NewStorage()
	if err != nil {
		return nil
	}
	return s
}

func (s *sIm) Conversations(ctx context.Context, req *v1.ConversationsReq) (*v1.ConversationsRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)

	m := dao.ImConversations.Ctx(ctx).Where("user_id", uid).WhereNull("deleted_at")
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	unreadVal, err := dao.ImConversations.Ctx(ctx).Where("user_id", uid).WhereNull("deleted_at").Sum("unread_count")
	if err != nil {
		return nil, err
	}

	var rows []entity.ImConversations
	if err = m.OrderDesc("updated_at, id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	peerIDs := make([]int64, 0, len(rows))
	msgIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		peerIDs = append(peerIDs, r.PeerUserId)
		if r.LastMessageId > 0 {
			msgIDs = append(msgIDs, r.LastMessageId)
		}
	}
	lat, lng, _, err := domain.ViewerCoords(ctx, uid)
	if err != nil {
		return nil, err
	}
	cards, err := domain.BuildUserCards(ctx, lat, lng, peerIDs, storageOrNil())
	if err != nil {
		return nil, err
	}
	msgMap := map[int64]entity.ImMessages{}
	if len(msgIDs) > 0 {
		var msgs []entity.ImMessages
		if err = dao.ImMessages.Ctx(ctx).WhereIn("id", msgIDs).Scan(&msgs); err != nil {
			return nil, err
		}
		for _, msg := range msgs {
			msgMap[msg.Id] = msg
		}
	}

	items := make([]shared.Conversation, 0, len(rows))
	for _, r := range rows {
		msg := msgMap[r.LastMessageId]
		var lastAt int64
		if msg.CreatedAt != nil {
			lastAt = msg.CreatedAt.Unix()
		} else if r.UpdatedAt != nil {
			lastAt = r.UpdatedAt.Unix()
		}
		items = append(items, shared.Conversation{
			Peer:          cards[r.PeerUserId],
			ConvID:        ConvID(uid, r.PeerUserId),
			LastContent:   msg.Content,
			LastMessageAt: lastAt,
			UnreadCount:   r.UnreadCount,
		})
	}
	return &v1.ConversationsRes{
		Items:       items,
		Total:       total,
		UnreadTotal: int(unreadVal),
	}, nil
}

func (s *sIm) Start(ctx context.Context, req *v1.StartReq) (*v1.StartRes, error) {
	uid := identity.From(ctx).ID
	if req.PeerUserID == uid {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	var peer *entity.Users
	if err := dao.Users.Ctx(ctx).Where("id", req.PeerUserID).Scan(&peer); err != nil {
		return nil, err
	}
	if peer == nil || peer.Status != "active" {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, uid, req.PeerUserID)
	if err != nil {
		return nil, err
	}
	if byPeer {
		return nil, gerror.NewCode(consts.ErrBlockedByPeer)
	}
	if byMe {
		return nil, gerror.NewCode(consts.ErrInBlacklist)
	}

	var existing *entity.ImConversations
	if err = dao.ImConversations.Ctx(ctx).Where("user_id", uid).Where("peer_user_id", req.PeerUserID).Scan(&existing); err != nil {
		return nil, err
	}

	remaining := 0
	if existing == nil || existing.LastMessageId == 0 {
		_, remaining, err = domain.ConsumeActionQuota(ctx, uid, req.PeerUserID, "chat", nil)
		if err != nil {
			return nil, err
		}
	} else {
		var vp *entity.UserProfiles
		_ = dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&vp)
		sex := ""
		if vp != nil {
			sex = vp.Sex
		}
		q, e := domain.ComputeQuota(ctx, uid, sex)
		if e != nil {
			return nil, e
		}
		remaining = q.ChatRemaining + q.FemaleChatRemaining
	}

	if _, err = g.DB().Ctx(ctx).Exec(ctx, `
		INSERT INTO im_conversations(user_id, peer_user_id, deleted_at)
		VALUES($1,$2,NULL)
		ON CONFLICT (user_id, peer_user_id)
		DO UPDATE SET deleted_at=NULL, updated_at=now()
	`, uid, req.PeerUserID); err != nil {
		return nil, err
	}

	lat, lng, _, err := domain.ViewerCoords(ctx, uid)
	if err != nil {
		return nil, err
	}
	cards, err := domain.BuildUserCards(ctx, lat, lng, []int64{req.PeerUserID}, storageOrNil())
	if err != nil {
		return nil, err
	}
	return &v1.StartRes{
		Conversation: shared.Conversation{
			Peer:          cards[req.PeerUserID],
			ConvID:        ConvID(uid, req.PeerUserID),
			LastMessageAt: time.Now().Unix(),
		},
		Remaining: remaining,
	}, nil
}

func (s *sIm) History(ctx context.Context, req *v1.HistoryReq) (*v1.HistoryRes, error) {
	uid := identity.From(ctx).ID
	limit := req.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	m := dao.ImMessages.Ctx(ctx).Where("conv_id", ConvID(uid, req.PeerUserID))
	if req.BeforeID > 0 {
		m = m.WhereLT("id", req.BeforeID)
	}
	var rows []entity.ImMessages
	if err := m.OrderDesc("id").Limit(limit + 1).Scan(&rows); err != nil {
		return nil, err
	}
	hasMore := false
	if len(rows) > limit {
		hasMore = true
		rows = rows[:limit]
	}
	items := make([]shared.Message, 0, len(rows))
	for _, r := range rows {
		var sent int64
		if r.CreatedAt != nil {
			sent = r.CreatedAt.Unix()
		}
		items = append(items, shared.Message{
			ID:         r.Id,
			ConvID:     r.ConvId,
			FromUserID: r.FromUserId,
			ToUserID:   r.ToUserId,
			Content:    r.Content,
			MsgType:    r.MsgType,
			SentAt:     sent,
		})
	}
	return &v1.HistoryRes{Items: items, HasMore: hasMore}, nil
}

func (s *sIm) Read(ctx context.Context, req *v1.ReadReq) (*v1.ReadRes, error) {
	uid := identity.From(ctx).ID
	_, err := g.DB().Ctx(ctx).Exec(ctx, `
		UPDATE im_conversations
		SET last_read_message_id = GREATEST(COALESCE(last_read_message_id, 0), $1),
		    unread_count = 0,
		    updated_at = now()
		WHERE user_id = $2 AND peer_user_id = $3
	`, req.LastReadMsgID, uid, req.PeerUserID)
	if err != nil {
		return nil, err
	}
	return &v1.ReadRes{}, nil
}

func (s *sIm) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	uid := identity.From(ctx).ID
	_, err := dao.ImConversations.Ctx(ctx).
		Where("user_id", uid).
		Where("peer_user_id", req.PeerUserID).
		Data(g.Map{"deleted_at": time.Now(), "unread_count": 0, "updated_at": time.Now()}).
		Update()
	if err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func (s *sIm) Notifications(ctx context.Context, req *v1.NotificationsReq) (*v1.NotificationsRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	m := dao.SystemNotifications.Ctx(ctx).Where("user_id", uid)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.SystemNotifications
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.Notification, 0, len(rows))
	for _, r := range rows {
		var ts int64
		if r.CreatedAt != nil {
			ts = r.CreatedAt.Unix()
		}
		items = append(items, shared.Notification{
			ID:        r.Id,
			Title:     r.Title,
			Content:   r.Content,
			Read:      r.IsRead,
			CreatedAt: ts,
		})
	}
	return &v1.NotificationsRes{Items: items, Total: total}, nil
}

func (s *sIm) ReadNotification(ctx context.Context, req *v1.ReadNotificationReq) (*v1.ReadNotificationRes, error) {
	uid := identity.From(ctx).ID
	var row *entity.SystemNotifications
	if err := dao.SystemNotifications.Ctx(ctx).Where("id", req.ID).Scan(&row); err != nil {
		return nil, err
	}
	if row == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	if row.UserId != uid {
		return nil, gerror.NewCode(consts.ErrNotResourceOwner)
	}
	_, err := dao.SystemNotifications.Ctx(ctx).Where("id", req.ID).Data(g.Map{"is_read": true, "updated_at": time.Now()}).Update()
	if err != nil {
		return nil, err
	}
	return &v1.ReadNotificationRes{}, nil
}

func (s *sIm) CustomerService(ctx context.Context, _ *v1.CustomerServiceReq) (*v1.CustomerServiceRes, error) {
	uid := identity.From(ctx).ID
	csID, err := configcenter.Decode[int64](ctx, "app.customerServiceUserId")
	if err != nil || csID <= 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	var csUser *entity.Users
	if err = dao.Users.Ctx(ctx).Where("id", csID).Where("status", "active").Scan(&csUser); err != nil {
		return nil, err
	}
	if csUser == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	if csID != uid {
		if _, err = g.DB().Ctx(ctx).Exec(ctx, `
			INSERT INTO im_conversations(user_id, peer_user_id, deleted_at)
			VALUES($1,$2,NULL)
			ON CONFLICT (user_id, peer_user_id)
			DO UPDATE SET deleted_at=NULL, updated_at=now()
		`, uid, csID); err != nil {
			return nil, err
		}
	}
	lat, lng, _, err := domain.ViewerCoords(ctx, uid)
	if err != nil {
		return nil, err
	}
	cards, err := domain.BuildUserCards(ctx, lat, lng, []int64{csID}, storageOrNil())
	if err != nil {
		return nil, err
	}
	return &v1.CustomerServiceRes{
		Conversation: shared.Conversation{
			Peer:          cards[csID],
			ConvID:        ConvID(uid, csID),
			LastMessageAt: time.Now().Unix(),
		},
	}, nil
}

func (s *sIm) Websocket(_ context.Context, _ *v1.WebsocketReq) (*v1.WebsocketRes, error) {
	return nil, gerror.NewCode(consts.ErrInvalidParam)
}
