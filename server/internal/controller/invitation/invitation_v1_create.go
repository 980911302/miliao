package invitation

import (
	"context"
	v1 "server/api/invitation/v1"
	"server/internal/service"
)

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	return service.Invitation().Create(ctx, req)
}
