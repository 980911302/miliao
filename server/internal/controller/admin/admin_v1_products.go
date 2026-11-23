package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) Products(ctx context.Context, req *v1.ProductsReq) (*v1.ProductsRes, error) {
	return service.Admin().Products(ctx, req)
}
