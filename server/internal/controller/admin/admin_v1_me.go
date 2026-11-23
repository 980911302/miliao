package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Me(ctx context.Context, req *v1.MeReq) (*v1.MeRes, error) {
	return service.Admin().Me(ctx, req)
}
