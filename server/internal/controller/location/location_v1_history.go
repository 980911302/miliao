package location

import (
	"context"
	v1 "server/api/location/v1"
	"server/internal/service"
)

func (c *ControllerV1) History(ctx context.Context, req *v1.HistoryReq) (*v1.HistoryRes, error) {
	return service.Location().History(ctx, req)
}
