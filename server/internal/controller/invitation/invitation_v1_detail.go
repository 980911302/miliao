package invitation

import (
	"context"
	v1 "server/api/invitation/v1"
	"server/internal/service"
)

func (c *ControllerV1) Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error) {
	return service.Invitation().Detail(ctx, req)
}
