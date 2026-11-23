package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Configs(ctx context.Context, req *v1.ConfigsReq) (*v1.ConfigsRes, error) {
	return service.Admin().Configs(ctx, req)
}
