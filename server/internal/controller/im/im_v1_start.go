package im

import (
	"context"
	v1 "server/api/im/v1"
	"server/internal/service"
)

func (c *ControllerV1) Start(ctx context.Context, req *v1.StartReq) (*v1.StartRes, error) {
	return service.Im().Start(ctx, req)
}
