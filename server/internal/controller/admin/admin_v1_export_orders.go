package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) ExportOrders(ctx context.Context, req *v1.ExportOrdersReq) (*v1.ExportOrdersRes, error) {
	return service.Admin().ExportOrders(ctx, req)
}
