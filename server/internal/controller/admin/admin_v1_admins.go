package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Admins(ctx context.Context, req *v1.AdminsReq) (*v1.AdminsRes, error) {
	return service.Admin().Admins(ctx, req)
}
