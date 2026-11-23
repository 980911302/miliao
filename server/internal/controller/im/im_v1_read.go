package im

import (
	"context"
	v1 "server/api/im/v1"
	"server/internal/service"
)

func (c *ControllerV1) Read(ctx context.Context, req *v1.ReadReq) (*v1.ReadRes, error) {
	return service.Im().Read(ctx, req)
}
