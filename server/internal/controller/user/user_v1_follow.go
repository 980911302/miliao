package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Follow(ctx context.Context, req *v1.FollowReq) (*v1.FollowRes, error) {
	return service.User().Follow(ctx, req)
}
