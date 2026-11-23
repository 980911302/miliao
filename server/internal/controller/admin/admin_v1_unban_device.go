package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) UnbanDevice(ctx context.Context, req *v1.UnbanDeviceReq) (*v1.UnbanDeviceRes, error) {
	return service.Admin().UnbanDevice(ctx, req)
}
