package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) ReviewVideo(ctx context.Context, req *v1.ReviewVideoReq) (*v1.ReviewVideoRes, error) {
	return service.Admin().ReviewVideo(ctx, req)
}
