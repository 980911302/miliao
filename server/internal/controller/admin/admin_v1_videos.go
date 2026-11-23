package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Videos(ctx context.Context, req *v1.VideosReq) (*v1.VideosRes, error) {
	return service.Admin().Videos(ctx, req)
}
