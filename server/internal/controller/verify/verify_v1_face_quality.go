package verify

import (
	"context"
	v1 "server/api/verify/v1"
	"server/internal/service"
)

func (c *ControllerV1) FaceQuality(ctx context.Context, req *v1.FaceQualityReq) (*v1.FaceQualityRes, error) {
	return service.Verify().FaceQuality(ctx, req)
}
