package location

import (
	"context"
	v1 "server/api/location/v1"
	"server/internal/service"
)

func (c *ControllerV1) Cities(ctx context.Context, req *v1.CitiesReq) (*v1.CitiesRes, error) {
	return service.Location().Cities(ctx, req)
}
