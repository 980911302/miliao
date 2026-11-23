package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type ConversationsReq struct {
	g.Meta `path:"/app/v1/im/conversations" method:"get" tags:"Im" summary:"单聊会话列表" security:"AppJWT"`
	shared.Page
}
type ConversationsRes struct {
	Items       []shared.Conversation `json:"items" dc:"分页数据"`
	Total       int                   `json:"total" dc:"总数"`
	UnreadTotal int                   `json:"unreadTotal" dc:"总未读"`
}
type StartReq struct {
	g.Meta     `path:"/app/v1/im/conversations" method:"post" tags:"Im" summary:"确认每日配额后发起聊天" security:"AppJWT"`
	PeerUserID int64 `json:"peerUserId" v:"required|min:1" dc:"对方用户ID"`
}
type StartRes struct {
	Conversation shared.Conversation `json:"conversation" dc:"会话"`
	Remaining    int                 `json:"remaining" dc:"剩余配额"`
}
type HistoryReq struct {
	g.Meta     `path:"/app/v1/im/messages" method:"get" tags:"Im" summary:"历史消息游标分页" security:"AppJWT"`
	PeerUserID int64 `json:"peerUserId" v:"required|min:1" dc:"对方用户ID"`
	BeforeID   int64 `json:"beforeId" v:"min:1" dc:"上页最早消息ID"`
	Limit      int   `json:"limit" v:"min:1|max:100" dc:"最多100条"`
}
type HistoryRes struct {
	Items   []shared.Message `json:"items" dc:"历史消息"`
	HasMore bool             `json:"hasMore" dc:"还有更早消息"`
}
type ReadReq struct {
	g.Meta        `path:"/app/v1/im/conversations/read" method:"post" tags:"Im" summary:"会话已读清零" security:"AppJWT"`
	PeerUserID    int64 `json:"peerUserId" v:"required|min:1" dc:"对方用户ID"`
	LastReadMsgID int64 `json:"lastReadMsgId" v:"required|min:1" dc:"最后已读消息ID"`
}
type ReadRes struct {
}
type DeleteReq struct {
	g.Meta     `path:"/app/v1/im/conversations/{peerUserId}" method:"delete" tags:"Im" summary:"本人侧删除会话" security:"AppJWT"`
	PeerUserID int64 `json:"peerUserId" v:"required|min:1" dc:"对方用户ID"`
}
type DeleteRes struct {
}
type NotificationsReq struct {
	g.Meta `path:"/app/v1/im/notifications" method:"get" tags:"Im" summary:"消息助手系统通知" security:"AppJWT"`
	shared.Page
}
type NotificationsRes struct {
	Items []shared.Notification `json:"items" dc:"分页数据"`
	Total int                   `json:"total" dc:"总数"`
}
type ReadNotificationReq struct {
	g.Meta `path:"/app/v1/im/notifications/{id}/read" method:"post" tags:"Im" summary:"系统通知已读" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type ReadNotificationRes struct {
}
type CustomerServiceReq struct {
	g.Meta `path:"/app/v1/im/customer-service" method:"post" tags:"Im" summary:"官方客服会话" security:"AppJWT"`
}
type CustomerServiceRes struct {
	Conversation shared.Conversation `json:"conversation" dc:"客服会话"`
}
type WebsocketReq struct {
	g.Meta `path:"/app/v1/im/ws" method:"get" tags:"Im" summary:"WebSocket升级端点详见ws_im_v1.md" security:"AppJWT"`
}
type WebsocketRes struct {
}
