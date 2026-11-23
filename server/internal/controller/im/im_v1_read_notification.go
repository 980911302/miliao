package im

import (
	"context"
	v1 "server/api/im/v1"
	"server/internal/service"
)

func (c *ControllerV1) ReadNotification(ctx context.Context, req *v1.ReadNotificationReq) (*v1.ReadNotificationRes, error) {
	return service.Im().ReadNotification(ctx, req)
}
