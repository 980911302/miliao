package pay

import (
	"context"
	v1 "server/api/pay/v1"
	"server/internal/service"
)

func (c *ControllerV1) CreateOrder(ctx context.Context, req *v1.CreateOrderReq) (*v1.CreateOrderRes, error) {
	return service.Pay().CreateOrder(ctx, req)
}
