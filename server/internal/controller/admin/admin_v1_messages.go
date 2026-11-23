package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Messages(ctx context.Context, req *v1.MessagesReq) (*v1.MessagesRes, error) {
	return service.Admin().Messages(ctx, req)
}
