package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Videos(ctx context.Context, req *v1.VideosReq) (*v1.VideosRes, error) {
	return service.User().Videos(ctx, req)
}
