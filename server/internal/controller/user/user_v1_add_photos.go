package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) AddPhotos(ctx context.Context, req *v1.AddPhotosReq) (*v1.AddPhotosRes, error) {
	return service.User().AddPhotos(ctx, req)
}
