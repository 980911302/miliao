package im

import (
	"context"
	v1 "server/api/im/v1"
	"server/internal/service"
)

func (c *ControllerV1) History(ctx context.Context, req *v1.HistoryReq) (*v1.HistoryRes, error) {
	return service.Im().History(ctx, req)
}
