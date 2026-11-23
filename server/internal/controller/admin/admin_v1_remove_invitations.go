package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) RemoveInvitations(ctx context.Context, req *v1.RemoveInvitationsReq) (*v1.RemoveInvitationsRes, error) {
	return service.Admin().RemoveInvitations(ctx, req)
}
