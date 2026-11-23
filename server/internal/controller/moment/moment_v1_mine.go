package moment

import (
	"context"
	v1 "server/api/moment/v1"
	"server/internal/service"
)

func (c *ControllerV1) Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error) {
	return service.Moment().Mine(ctx, req)
}
