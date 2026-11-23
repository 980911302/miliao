// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package location

import (
	"context"

	"server/api/location/v1"
)

type ILocationV1 interface {
	Report(ctx context.Context, req *v1.ReportReq) (res *v1.ReportRes, err error)
	History(ctx context.Context, req *v1.HistoryReq) (res *v1.HistoryRes, err error)
	POISearch(ctx context.Context, req *v1.POISearchReq) (res *v1.POISearchRes, err error)
	Cities(ctx context.Context, req *v1.CitiesReq) (res *v1.CitiesRes, err error)
}
