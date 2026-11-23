package moment

import (
	"context"
	v1 "server/api/moment/v1"
	"server/internal/service"
)

func (c *ControllerV1) News(ctx context.Context, req *v1.NewsReq) (*v1.NewsRes, error) {
	return service.Moment().News(ctx, req)
}
