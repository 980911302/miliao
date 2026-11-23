// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/vip/v1"
)

type (
	IVip interface {
		Products(ctx context.Context, req *v1.ProductsReq) (*v1.ProductsRes, error)
		Status(ctx context.Context, req *v1.StatusReq) (*v1.StatusRes, error)
		Authorize(ctx context.Context, req *v1.AuthorizeReq) (*v1.AuthorizeRes, error)
	}
)

var (
	localVip IVip
)

func Vip() IVip {
	if localVip == nil {
		panic("implement not found for interface IVip, forgot register?")
	}
	return localVip
}

func RegisterVip(i IVip) {
	localVip = i
}
