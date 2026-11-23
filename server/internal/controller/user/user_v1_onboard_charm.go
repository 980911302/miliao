package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) OnboardCharm(ctx context.Context, req *v1.OnboardCharmReq) (*v1.OnboardCharmRes, error) {
	return service.User().OnboardCharm(ctx, req)
}
