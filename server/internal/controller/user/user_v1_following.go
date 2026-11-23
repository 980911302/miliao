package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Following(ctx context.Context, req *v1.FollowingReq) (*v1.FollowingRes, error) {
	return service.User().Following(ctx, req)
}
