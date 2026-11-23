package config

import (
	"context"
	v1 "server/api/config/v1"
	"server/internal/service"
)

func (c *ControllerV1) Bootstrap(ctx context.Context, req *v1.BootstrapReq) (*v1.BootstrapRes, error) {
	return service.Config().Bootstrap(ctx, req)
}
