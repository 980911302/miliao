package user

import (
	"context"
	v1 "server/api/user/v1"
	"server/internal/service"
)

func (c *ControllerV1) Interactions(ctx context.Context, req *v1.InteractionsReq) (*v1.InteractionsRes, error) {
	return service.User().Interactions(ctx, req)
}
