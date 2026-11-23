package blacklist

import (
	"context"
	v1 "server/api/blacklist/v1"
	"server/internal/service"
)

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	return service.Blacklist().List(ctx, req)
}
