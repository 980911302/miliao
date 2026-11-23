package pay

import (
	"context"
	v1 "server/api/pay/v1"
	"server/internal/service"
)

func (c *ControllerV1) HuaweiVerify(ctx context.Context, req *v1.HuaweiVerifyReq) (*v1.HuaweiVerifyRes, error) {
	return service.Pay().HuaweiVerify(ctx, req)
}
