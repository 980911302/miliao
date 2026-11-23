package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Photos(ctx context.Context, req *v1.PhotosReq) (*v1.PhotosRes, error) {
	return service.User().Photos(ctx, req)
}
