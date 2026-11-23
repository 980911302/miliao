package location

import (
	"context"
	v1 "server/api/location/v1"
	"server/internal/service"
)

func (c *ControllerV1) Report(ctx context.Context, req *v1.ReportReq) (*v1.ReportRes, error) {
	return service.Location().Report(ctx, req)
}
