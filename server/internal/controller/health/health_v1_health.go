package health

import (
	"context"
	v1 "server/api/health/v1"
	"server/internal/service"
)

func (c *ControllerV1) Health(ctx context.Context, req *v1.HealthReq) (*v1.HealthRes, error) {
	return service.Health().Health(ctx, req)
}
