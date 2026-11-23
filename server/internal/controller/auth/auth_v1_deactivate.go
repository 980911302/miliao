package auth

import (
	"context"
	v1 "server/api/auth/v1"
	"server/internal/service"
)

func (c *ControllerV1) Deactivate(ctx context.Context, req *v1.DeactivateReq) (*v1.DeactivateRes, error) {
	return service.Auth().Deactivate(ctx, req)
}
