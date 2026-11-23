package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) PlayVideo(ctx context.Context, req *v1.PlayVideoReq) (*v1.PlayVideoRes, error) {
	return service.User().PlayVideo(ctx, req)
}
