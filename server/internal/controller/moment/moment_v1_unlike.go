package moment

import (
	"context"
	v1 "server/api/moment/v1"
	"server/internal/service"
)

func (c *ControllerV1) Unlike(ctx context.Context, req *v1.UnlikeReq) (*v1.UnlikeRes, error) {
	return service.Moment().Unlike(ctx, req)
}
