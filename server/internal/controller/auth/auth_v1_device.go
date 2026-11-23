package auth

import (
	"context"
	v1 "server/api/auth/v1"
	"server/internal/service"
)

func (c *ControllerV1) Device(ctx context.Context, req *v1.DeviceReq) (*v1.DeviceRes, error) {
	return service.Auth().Device(ctx, req)
}
