package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Usage(ctx context.Context, req *v1.UsageReq) (*v1.UsageRes, error) {
	return service.Admin().Usage(ctx, req)
}
