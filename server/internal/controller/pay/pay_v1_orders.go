package pay

import (
	"context"
	v1 "server/api/pay/v1"
	"server/internal/service"
)

func (c *ControllerV1) Orders(ctx context.Context, req *v1.OrdersReq) (*v1.OrdersRes, error) {
	return service.Pay().Orders(ctx, req)
}
