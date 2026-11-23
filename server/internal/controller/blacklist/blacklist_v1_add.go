package blacklist

import (
	"context"
	v1 "server/api/blacklist/v1"
	"server/internal/service"
)

func (c *ControllerV1) Add(ctx context.Context, req *v1.AddReq) (*v1.AddRes, error) {
	return service.Blacklist().Add(ctx, req)
}
