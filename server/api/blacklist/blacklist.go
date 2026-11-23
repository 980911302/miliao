// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package blacklist

import (
	"context"

	"server/api/blacklist/v1"
)

type IBlacklistV1 interface {
	List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error)
	Add(ctx context.Context, req *v1.AddReq) (res *v1.AddRes, err error)
	Remove(ctx context.Context, req *v1.RemoveReq) (res *v1.RemoveRes, err error)
}
