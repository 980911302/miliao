package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Privacy(ctx context.Context, req *v1.PrivacyReq) (*v1.PrivacyRes, error) {
	return service.User().Privacy(ctx, req)
}
