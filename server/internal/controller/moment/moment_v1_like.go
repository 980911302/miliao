package moment

import (
	"context"
	v1 "server/api/moment/v1"
	"server/internal/service"
)

func (c *ControllerV1) Like(ctx context.Context, req *v1.LikeReq) (*v1.LikeRes, error) {
	return service.Moment().Like(ctx, req)
}
