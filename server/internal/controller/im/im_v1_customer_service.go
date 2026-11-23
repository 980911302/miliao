package im

import (
	"context"
	v1 "server/api/im/v1"
	"server/internal/service"
)

func (c *ControllerV1) CustomerService(ctx context.Context, req *v1.CustomerServiceReq) (*v1.CustomerServiceRes, error) {
	return service.Im().CustomerService(ctx, req)
}
