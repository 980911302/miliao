package moment

import (
	"context"
	v1 "server/api/moment/v1"
	"server/internal/service"
)

func (c *ControllerV1) NewsDetail(ctx context.Context, req *v1.NewsDetailReq) (*v1.NewsDetailRes, error) {
	return service.Moment().NewsDetail(ctx, req)
}
