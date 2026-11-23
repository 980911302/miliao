// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/pay/v1"
)

type (
	IPay interface {
		CreateOrder(ctx context.Context, req *v1.CreateOrderReq) (*v1.CreateOrderRes, error)
		Orders(ctx context.Context, req *v1.OrdersReq) (*v1.OrdersRes, error)
		OrderDetail(ctx context.Context, req *v1.OrderDetailReq) (*v1.OrderDetailRes, error)
		HuaweiVerify(ctx context.Context, req *v1.HuaweiVerifyReq) (*v1.HuaweiVerifyRes, error)
		Restore(ctx context.Context, req *v1.RestoreReq) (*v1.RestoreRes, error)
		AlipayNotify(ctx context.Context, req *v1.AlipayNotifyReq) (*v1.AlipayNotifyRes, error)
	}
)

var (
	localPay IPay
)

func Pay() IPay {
	if localPay == nil {
		panic("implement not found for interface IPay, forgot register?")
	}
	return localPay
}

func RegisterPay(i IPay) {
	localPay = i
}
