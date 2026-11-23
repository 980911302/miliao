package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Moments(ctx context.Context, req *v1.MomentsReq) (*v1.MomentsRes, error) {
	return service.Admin().Moments(ctx, req)
}
