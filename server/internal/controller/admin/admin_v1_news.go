package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) News(ctx context.Context, req *v1.NewsReq) (*v1.NewsRes, error) {
	return service.Admin().News(ctx, req)
}
