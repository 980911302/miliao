package media

import (
	"context"
	v1 "server/api/media/v1"
	"server/internal/service"
)

func (c *ControllerV1) Presign(ctx context.Context, req *v1.PresignReq) (*v1.PresignRes, error) {
	return service.Media().Presign(ctx, req)
}
