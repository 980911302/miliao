package vip

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/vip/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sVip struct{}

func init() { service.RegisterVip(&sVip{}) }
func (s *sVip) Products(ctx context.Context, req *v1.ProductsReq) (*v1.ProductsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sVip) Status(ctx context.Context, req *v1.StatusReq) (*v1.StatusRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sVip) Authorize(ctx context.Context, req *v1.AuthorizeReq) (*v1.AuthorizeRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
