// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package pay

import (
	"context"

	"server/api/pay/v1"
)

type IPayV1 interface {
	CreateOrder(ctx context.Context, req *v1.CreateOrderReq) (res *v1.CreateOrderRes, err error)
	Orders(ctx context.Context, req *v1.OrdersReq) (res *v1.OrdersRes, err error)
	OrderDetail(ctx context.Context, req *v1.OrderDetailReq) (res *v1.OrderDetailRes, err error)
	HuaweiVerify(ctx context.Context, req *v1.HuaweiVerifyReq) (res *v1.HuaweiVerifyRes, err error)
	Restore(ctx context.Context, req *v1.RestoreReq) (res *v1.RestoreRes, err error)
	AlipayNotify(ctx context.Context, req *v1.AlipayNotifyReq) (res *v1.AlipayNotifyRes, err error)
}
