package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) DeleteVideo(ctx context.Context, req *v1.DeleteVideoReq) (*v1.DeleteVideoRes, error) {
	return service.User().DeleteVideo(ctx, req)
}
