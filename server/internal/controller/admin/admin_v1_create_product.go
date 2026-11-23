package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) CreateProduct(ctx context.Context, req *v1.CreateProductReq) (*v1.CreateProductRes, error) {
	return service.Admin().CreateProduct(ctx, req)
}
