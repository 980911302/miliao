// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package im

import (
	"context"

	"server/api/im/v1"
)

type IImV1 interface {
	Conversations(ctx context.Context, req *v1.ConversationsReq) (res *v1.ConversationsRes, err error)
	Start(ctx context.Context, req *v1.StartReq) (res *v1.StartRes, err error)
	History(ctx context.Context, req *v1.HistoryReq) (res *v1.HistoryRes, err error)
	Read(ctx context.Context, req *v1.ReadReq) (res *v1.ReadRes, err error)
	Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error)
	Notifications(ctx context.Context, req *v1.NotificationsReq) (res *v1.NotificationsRes, err error)
	ReadNotification(ctx context.Context, req *v1.ReadNotificationReq) (res *v1.ReadNotificationRes, err error)
	CustomerService(ctx context.Context, req *v1.CustomerServiceReq) (res *v1.CustomerServiceRes, err error)
	Websocket(ctx context.Context, req *v1.WebsocketReq) (res *v1.WebsocketRes, err error)
}
