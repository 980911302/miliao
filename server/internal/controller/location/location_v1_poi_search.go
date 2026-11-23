package location

import (
	"context"
	v1 "server/api/location/v1"
	"server/internal/service"
)

func (c *ControllerV1) POISearch(ctx context.Context, req *v1.POISearchReq) (*v1.POISearchRes, error) {
	return service.Location().POISearch(ctx, req)
}
