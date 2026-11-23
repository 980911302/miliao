package verify

import (
	"context"
	v1 "server/api/verify/v1"
	"server/internal/service"
)

func (c *ControllerV1) Status(ctx context.Context, req *v1.StatusReq) (*v1.StatusRes, error) {
	return service.Verify().Status(ctx, req)
}
