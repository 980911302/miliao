// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package vip

import (
	"context"

	"server/api/vip/v1"
)

type IVipV1 interface {
	Products(ctx context.Context, req *v1.ProductsReq) (res *v1.ProductsRes, err error)
	Status(ctx context.Context, req *v1.StatusReq) (res *v1.StatusRes, err error)
	Authorize(ctx context.Context, req *v1.AuthorizeReq) (res *v1.AuthorizeRes, err error)
}
