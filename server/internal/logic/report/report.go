package report

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/report/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sReport struct{}

func init() { service.RegisterReport(&sReport{}) }
func (s *sReport) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sReport) Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
