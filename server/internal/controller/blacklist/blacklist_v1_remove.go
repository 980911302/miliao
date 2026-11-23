package blacklist

import (
	"context"
	v1 "server/api/blacklist/v1"
	"server/internal/service"
)

func (c *ControllerV1) Remove(ctx context.Context, req *v1.RemoveReq) (*v1.RemoveRes, error) {
	return service.Blacklist().Remove(ctx, req)
}
