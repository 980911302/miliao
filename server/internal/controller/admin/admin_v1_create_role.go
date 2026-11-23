package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) CreateRole(ctx context.Context, req *v1.CreateRoleReq) (*v1.CreateRoleRes, error) {
	return service.Admin().CreateRole(ctx, req)
}
