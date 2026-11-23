package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) RefundUsage(ctx context.Context, req *v1.RefundUsageReq) (*v1.RefundUsageRes, error) {
	return service.Admin().RefundUsage(ctx, req)
}
