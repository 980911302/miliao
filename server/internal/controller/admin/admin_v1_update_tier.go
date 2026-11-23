package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) UpdateTier(ctx context.Context, req *v1.UpdateTierReq) (*v1.UpdateTierRes, error) {
	return service.Admin().UpdateTier(ctx, req)
}
