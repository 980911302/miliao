package auth

import (
	"context"
	v1 "server/api/auth/v1"
	"server/internal/service"
)

func (c *ControllerV1) SMS(ctx context.Context, req *v1.SMSReq) (*v1.SMSRes, error) {
	return service.Auth().SMS(ctx, req)
}
