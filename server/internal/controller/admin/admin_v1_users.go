package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Users(ctx context.Context, req *v1.UsersReq) (*v1.UsersRes, error) {
	return service.Admin().Users(ctx, req)
}
