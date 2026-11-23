package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) UserVerification(ctx context.Context, req *v1.UserVerificationReq) (*v1.UserVerificationRes, error) {
	return service.Admin().UserVerification(ctx, req)
}
