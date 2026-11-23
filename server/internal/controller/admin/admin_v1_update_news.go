package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) UpdateNews(ctx context.Context, req *v1.UpdateNewsReq) (*v1.UpdateNewsRes, error) {
	return service.Admin().UpdateNews(ctx, req)
}
