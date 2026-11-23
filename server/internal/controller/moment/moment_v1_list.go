package moment

import (
	"context"
	v1 "server/api/moment/v1"
	"server/internal/service"
)

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	return service.Moment().List(ctx, req)
}
