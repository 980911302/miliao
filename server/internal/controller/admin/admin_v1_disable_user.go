package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) DisableUser(ctx context.Context, req *v1.DisableUserReq) (*v1.DisableUserRes, error) {
	return service.Admin().DisableUser(ctx, req)
}
