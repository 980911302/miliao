// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package media

import (
	"context"

	"server/api/media/v1"
)

type IMediaV1 interface {
	Presign(ctx context.Context, req *v1.PresignReq) (res *v1.PresignRes, err error)
	Complete(ctx context.Context, req *v1.CompleteReq) (res *v1.CompleteRes, err error)
}
