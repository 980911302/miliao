// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package config

import (
	"context"

	"server/api/config/v1"
)

type IConfigV1 interface {
	Bootstrap(ctx context.Context, req *v1.BootstrapReq) (res *v1.BootstrapRes, err error)
}
