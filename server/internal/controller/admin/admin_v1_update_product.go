package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) UpdateProduct(ctx context.Context, req *v1.UpdateProductReq) (*v1.UpdateProductRes, error) {
	return service.Admin().UpdateProduct(ctx, req)
}
