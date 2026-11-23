package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) BannedDevices(ctx context.Context, req *v1.BannedDevicesReq) (*v1.BannedDevicesRes, error) {
	return service.Admin().BannedDevices(ctx, req)
}
