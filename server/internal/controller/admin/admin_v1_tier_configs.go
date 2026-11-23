package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) TierConfigs(ctx context.Context, req *v1.TierConfigsReq) (*v1.TierConfigsRes, error) {
	return service.Admin().TierConfigs(ctx, req)
}
