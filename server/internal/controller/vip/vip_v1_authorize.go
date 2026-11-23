package vip

import (
	"context"
	v1 "server/api/vip/v1"
	"server/internal/service"
)

func (c *ControllerV1) Authorize(ctx context.Context, req *v1.AuthorizeReq) (*v1.AuthorizeRes, error) {
	return service.Vip().Authorize(ctx, req)
}
