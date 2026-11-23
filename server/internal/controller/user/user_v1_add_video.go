package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) AddVideo(ctx context.Context, req *v1.AddVideoReq) (*v1.AddVideoRes, error) {
	return service.User().AddVideo(ctx, req)
}
