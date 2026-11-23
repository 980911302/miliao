package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) UnlockWechat(ctx context.Context, req *v1.UnlockWechatReq) (*v1.UnlockWechatRes, error) {
	return service.User().UnlockWechat(ctx, req)
}
