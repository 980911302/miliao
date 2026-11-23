package moment

import (
	"context"
	v1 "server/api/moment/v1"
	"server/internal/service"
)

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	return service.Moment().Delete(ctx, req)
}
