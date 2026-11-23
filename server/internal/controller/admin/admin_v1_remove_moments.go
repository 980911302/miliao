package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) RemoveMoments(ctx context.Context, req *v1.RemoveMomentsReq) (*v1.RemoveMomentsRes, error) {
	return service.Admin().RemoveMoments(ctx, req)
}
