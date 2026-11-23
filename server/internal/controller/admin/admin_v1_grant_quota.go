package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) GrantQuota(ctx context.Context, req *v1.GrantQuotaReq) (*v1.GrantQuotaRes, error) {
	return service.Admin().GrantQuota(ctx, req)
}
