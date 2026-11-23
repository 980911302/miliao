package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) DeleteNews(ctx context.Context, req *v1.DeleteNewsReq) (*v1.DeleteNewsRes, error) {
	return service.Admin().DeleteNews(ctx, req)
}
