// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/im/v1"
)

type (
	IIm interface {
		Conversations(ctx context.Context, req *v1.ConversationsReq) (*v1.ConversationsRes, error)
		Start(ctx context.Context, req *v1.StartReq) (*v1.StartRes, error)
		History(ctx context.Context, req *v1.HistoryReq) (*v1.HistoryRes, error)
		Read(ctx context.Context, req *v1.ReadReq) (*v1.ReadRes, error)
		Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error)
		Notifications(ctx context.Context, req *v1.NotificationsReq) (*v1.NotificationsRes, error)
		ReadNotification(ctx context.Context, req *v1.ReadNotificationReq) (*v1.ReadNotificationRes, error)
		CustomerService(ctx context.Context, req *v1.CustomerServiceReq) (*v1.CustomerServiceRes, error)
		Websocket(ctx context.Context, req *v1.WebsocketReq) (*v1.WebsocketRes, error)
	}
)

var (
	localIm IIm
)

func Im() IIm {
	if localIm == nil {
		panic("implement not found for interface IIm, forgot register?")
	}
	return localIm
}

func RegisterIm(i IIm) {
	localIm = i
}
