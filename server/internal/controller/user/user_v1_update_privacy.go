package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) UpdatePrivacy(ctx context.Context, req *v1.UpdatePrivacyReq) (*v1.UpdatePrivacyRes, error) {
	return service.User().UpdatePrivacy(ctx, req)
}
