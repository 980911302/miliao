package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) DeletePhoto(ctx context.Context, req *v1.DeletePhotoReq) (*v1.DeletePhotoRes, error) {
	return service.User().DeletePhoto(ctx, req)
}
