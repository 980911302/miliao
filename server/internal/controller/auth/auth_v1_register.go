package auth

import (
	"context"
	v1 "server/api/auth/v1"
	"server/internal/service"
)

func (c *ControllerV1) Register(ctx context.Context, req *v1.RegisterReq) (*v1.RegisterRes, error) {
	return service.Auth().Register(ctx, req)
}
