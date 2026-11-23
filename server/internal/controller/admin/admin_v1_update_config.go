package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) UpdateConfig(ctx context.Context, req *v1.UpdateConfigReq) (*v1.UpdateConfigRes, error) {
	return service.Admin().UpdateConfig(ctx, req)
}
