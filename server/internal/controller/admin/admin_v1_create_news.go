package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) CreateNews(ctx context.Context, req *v1.CreateNewsReq) (*v1.CreateNewsRes, error) {
	return service.Admin().CreateNews(ctx, req)
}
