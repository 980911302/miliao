package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) OnboardBasic(ctx context.Context, req *v1.OnboardBasicReq) (*v1.OnboardBasicRes, error) {
	return service.User().OnboardBasic(ctx, req)
}
