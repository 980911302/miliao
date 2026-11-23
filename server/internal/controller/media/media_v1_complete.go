package media

import (
	"context"
	v1 "server/api/media/v1"
	"server/internal/service"
)

func (c *ControllerV1) Complete(ctx context.Context, req *v1.CompleteReq) (*v1.CompleteRes, error) {
	return service.Media().Complete(ctx, req)
}
