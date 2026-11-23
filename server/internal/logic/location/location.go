package location

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/location/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sLocation struct{}

func init() { service.RegisterLocation(&sLocation{}) }
func (s *sLocation) Report(ctx context.Context, req *v1.ReportReq) (*v1.ReportRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sLocation) History(ctx context.Context, req *v1.HistoryReq) (*v1.HistoryRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sLocation) POISearch(ctx context.Context, req *v1.POISearchReq) (*v1.POISearchRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sLocation) Cities(ctx context.Context, req *v1.CitiesReq) (*v1.CitiesRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
