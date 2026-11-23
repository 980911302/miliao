package im

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/im/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sIm struct{}

func init() { service.RegisterIm(&sIm{}) }
func (s *sIm) Conversations(ctx context.Context, req *v1.ConversationsReq) (*v1.ConversationsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sIm) Start(ctx context.Context, req *v1.StartReq) (*v1.StartRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sIm) History(ctx context.Context, req *v1.HistoryReq) (*v1.HistoryRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sIm) Read(ctx context.Context, req *v1.ReadReq) (*v1.ReadRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sIm) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sIm) Notifications(ctx context.Context, req *v1.NotificationsReq) (*v1.NotificationsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sIm) ReadNotification(ctx context.Context, req *v1.ReadNotificationReq) (*v1.ReadNotificationRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sIm) CustomerService(ctx context.Context, req *v1.CustomerServiceReq) (*v1.CustomerServiceRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sIm) Websocket(ctx context.Context, req *v1.WebsocketReq) (*v1.WebsocketRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
