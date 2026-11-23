package moment

import (
	"context"
	v1 "server/api/moment/v1"
	"server/internal/service"
)

func (c *ControllerV1) Likes(ctx context.Context, req *v1.LikesReq) (*v1.LikesRes, error) {
	return service.Moment().Likes(ctx, req)
}
