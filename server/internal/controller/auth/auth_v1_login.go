package auth

import (
	"context"
	v1 "server/api/auth/v1"
	"server/internal/service"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error) {
	return service.Auth().Login(ctx, req)
}
