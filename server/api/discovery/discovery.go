// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package discovery

import (
	"context"

	"server/api/discovery/v1"
)

type IDiscoveryV1 interface {
	Users(ctx context.Context, req *v1.UsersReq) (res *v1.UsersRes, err error)
}
