package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Invitations(ctx context.Context, req *v1.InvitationsReq) (*v1.InvitationsRes, error) {
	return service.Admin().Invitations(ctx, req)
}
