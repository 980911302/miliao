package verify

import (
	"context"
	v1 "server/api/verify/v1"
	"server/internal/service"
)

func (c *ControllerV1) RealPerson(ctx context.Context, req *v1.RealPersonReq) (*v1.RealPersonRes, error) {
	return service.Verify().RealPerson(ctx, req)
}
