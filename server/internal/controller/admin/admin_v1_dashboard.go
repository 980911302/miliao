package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Dashboard(ctx context.Context, req *v1.DashboardReq) (*v1.DashboardRes, error) {
	return service.Admin().Dashboard(ctx, req)
}
