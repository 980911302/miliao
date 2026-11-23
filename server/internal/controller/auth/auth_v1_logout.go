package auth

import (
	"context"
	v1 "server/api/auth/v1"
	"server/internal/service"
)

func (c *ControllerV1) Logout(ctx context.Context, req *v1.LogoutReq) (*v1.LogoutRes, error) {
	return service.Auth().Logout(ctx, req)
}
