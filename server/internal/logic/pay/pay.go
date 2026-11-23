package pay

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/pay/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sPay struct{}

func init() { service.RegisterPay(&sPay{}) }
func (s *sPay) CreateOrder(ctx context.Context, req *v1.CreateOrderReq) (*v1.CreateOrderRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sPay) Orders(ctx context.Context, req *v1.OrdersReq) (*v1.OrdersRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sPay) OrderDetail(ctx context.Context, req *v1.OrderDetailReq) (*v1.OrderDetailRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sPay) HuaweiVerify(ctx context.Context, req *v1.HuaweiVerifyReq) (*v1.HuaweiVerifyRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sPay) Restore(ctx context.Context, req *v1.RestoreReq) (*v1.RestoreRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sPay) AlipayNotify(ctx context.Context, req *v1.AlipayNotifyReq) (*v1.AlipayNotifyRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
