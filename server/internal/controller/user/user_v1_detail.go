package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error) {
	return service.User().Detail(ctx, req)
}
