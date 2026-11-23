package im

import (
	"context"
	v1 "server/api/im/v1"
	"server/internal/service"
)

func (c *ControllerV1) Notifications(ctx context.Context, req *v1.NotificationsReq) (*v1.NotificationsRes, error) {
	return service.Im().Notifications(ctx, req)
}
