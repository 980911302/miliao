package im

import (
	"context"
	v1 "server/api/im/v1"
	"server/internal/service"
)

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	return service.Im().Delete(ctx, req)
}
