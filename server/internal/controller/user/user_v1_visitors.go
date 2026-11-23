package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Visitors(ctx context.Context, req *v1.VisitorsReq) (*v1.VisitorsRes, error) {
	return service.User().Visitors(ctx, req)
}
