// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package report

import (
	"context"

	"server/api/report/v1"
)

type IReportV1 interface {
	Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error)
	Mine(ctx context.Context, req *v1.MineReq) (res *v1.MineRes, err error)
}
