package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Me(ctx context.Context, req *v1.MeReq) (*v1.MeRes, error) {
	return service.User().Me(ctx, req)
}
