package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Unfollow(ctx context.Context, req *v1.UnfollowReq) (*v1.UnfollowRes, error) {
	return service.User().Unfollow(ctx, req)
}
