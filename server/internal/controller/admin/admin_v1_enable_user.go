package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) EnableUser(ctx context.Context, req *v1.EnableUserReq) (*v1.EnableUserRes, error) {
	return service.Admin().EnableUser(ctx, req)
}
