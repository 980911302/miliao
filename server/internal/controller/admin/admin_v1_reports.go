package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Reports(ctx context.Context, req *v1.ReportsReq) (*v1.ReportsRes, error) {
	return service.Admin().Reports(ctx, req)
}
