package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Roles(ctx context.Context, req *v1.RolesReq) (*v1.RolesRes, error) {
	return service.Admin().Roles(ctx, req)
}
