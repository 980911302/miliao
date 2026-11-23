package verify

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/verify/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sVerify struct{}

func init() { service.RegisterVerify(&sVerify{}) }
func (s *sVerify) Status(ctx context.Context, req *v1.StatusReq) (*v1.StatusRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sVerify) FaceQuality(ctx context.Context, req *v1.FaceQualityReq) (*v1.FaceQualityRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sVerify) LivenessSession(ctx context.Context, req *v1.LivenessSessionReq) (*v1.LivenessSessionRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sVerify) RealPerson(ctx context.Context, req *v1.RealPersonReq) (*v1.RealPersonRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
