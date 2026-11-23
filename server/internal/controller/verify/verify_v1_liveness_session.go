package verify

import (
	"context"
	v1 "server/api/verify/v1"
	"server/internal/service"
)

func (c *ControllerV1) LivenessSession(ctx context.Context, req *v1.LivenessSessionReq) (*v1.LivenessSessionRes, error) {
	return service.Verify().LivenessSession(ctx, req)
}
