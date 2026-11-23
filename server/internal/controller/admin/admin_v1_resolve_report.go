package admin

import (
	"context"
	v1 "server/api/admin/v1"
	"server/internal/service"
)

func (c *ControllerV1) ResolveReport(ctx context.Context, req *v1.ResolveReportReq) (*v1.ResolveReportRes, error) {
	return service.Admin().ResolveReport(ctx, req)
}
