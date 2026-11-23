package auth

import (
	"context"
	v1 "server/api/auth/v1"
	"server/internal/service"
)

func (c *ControllerV1) ResetPassword(ctx context.Context, req *v1.ResetPasswordReq) (*v1.ResetPasswordRes, error) {
	return service.Auth().ResetPassword(ctx, req)
}
