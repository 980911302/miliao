package pay

import (
	"context"
	v1 "server/api/pay/v1"
	"server/internal/service"
)

func (c *ControllerV1) Restore(ctx context.Context, req *v1.RestoreReq) (*v1.RestoreRes, error) {
	return service.Pay().Restore(ctx, req)
}
