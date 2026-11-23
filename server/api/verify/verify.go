// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package verify

import (
	"context"

	"server/api/verify/v1"
)

type IVerifyV1 interface {
	Status(ctx context.Context, req *v1.StatusReq) (res *v1.StatusRes, err error)
	FaceQuality(ctx context.Context, req *v1.FaceQualityReq) (res *v1.FaceQualityRes, err error)
	LivenessSession(ctx context.Context, req *v1.LivenessSessionReq) (res *v1.LivenessSessionRes, err error)
	RealPerson(ctx context.Context, req *v1.RealPersonReq) (res *v1.RealPersonRes, err error)
}
