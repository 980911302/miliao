package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Logout(ctx context.Context, req *v1.LogoutReq) (*v1.LogoutRes, error) {
	return service.Admin().Logout(ctx, req)
}
