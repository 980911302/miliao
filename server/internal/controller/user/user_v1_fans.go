package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Fans(ctx context.Context, req *v1.FansReq) (*v1.FansRes, error) {
	return service.User().Fans(ctx, req)
}
