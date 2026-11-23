package vip

import (
	"context"
	v1 "server/api/vip/v1"
	"server/internal/service"
)

func (c *ControllerV1) Status(ctx context.Context, req *v1.StatusReq) (*v1.StatusRes, error) {
	return service.Vip().Status(ctx, req)
}
