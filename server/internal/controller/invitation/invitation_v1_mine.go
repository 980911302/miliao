package invitation

import (
	"context"
	v1 "server/api/invitation/v1"
	"server/internal/service"
)

func (c *ControllerV1) Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error) {
	return service.Invitation().Mine(ctx, req)
}
