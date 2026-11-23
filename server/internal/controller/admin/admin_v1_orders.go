package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Orders(ctx context.Context, req *v1.OrdersReq) (*v1.OrdersRes, error) {
	return service.Admin().Orders(ctx, req)
}
