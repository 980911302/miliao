package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) UserMembership(ctx context.Context, req *v1.UserMembershipReq) (*v1.UserMembershipRes, error) {
	return service.Admin().UserMembership(ctx, req)
}
