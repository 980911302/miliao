package blacklist

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/blacklist/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sBlacklist struct{}

func init() { service.RegisterBlacklist(&sBlacklist{}) }
func (s *sBlacklist) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sBlacklist) Add(ctx context.Context, req *v1.AddReq) (*v1.AddRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sBlacklist) Remove(ctx context.Context, req *v1.RemoveReq) (*v1.RemoveRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
