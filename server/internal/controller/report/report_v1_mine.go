package report

import (
	"context"
	v1 "server/api/report/v1"
	"server/internal/service"
)

func (c *ControllerV1) Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error) {
	return service.Report().Mine(ctx, req)
}
