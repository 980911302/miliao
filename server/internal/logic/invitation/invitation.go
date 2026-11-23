package invitation

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/invitation/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sInvitation struct{}

func init() { service.RegisterInvitation(&sInvitation{}) }
func (s *sInvitation) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sInvitation) Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sInvitation) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sInvitation) Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sInvitation) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
