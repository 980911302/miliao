package invitation

import (
	"context"
	v1 "server/api/invitation/v1"
	"server/internal/service"
)

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	return service.Invitation().Delete(ctx, req)
}
