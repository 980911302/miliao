package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) BindWechat(ctx context.Context, req *v1.BindWechatReq) (*v1.BindWechatRes, error) {
	return service.User().BindWechat(ctx, req)
}
