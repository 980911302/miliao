package pay

import (
	"context"
	v1 "server/api/pay/v1"
	"server/internal/service"
)

func (c *ControllerV1) AlipayNotify(ctx context.Context, req *v1.AlipayNotifyReq) (*v1.AlipayNotifyRes, error) {
	return service.Pay().AlipayNotify(ctx, req)
}
