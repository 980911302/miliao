package moment

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/moment/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sMoment struct{}

func init() { service.RegisterMoment(&sMoment{}) }
func (s *sMoment) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sMoment) Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sMoment) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sMoment) Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sMoment) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sMoment) Like(ctx context.Context, req *v1.LikeReq) (*v1.LikeRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sMoment) Unlike(ctx context.Context, req *v1.UnlikeReq) (*v1.UnlikeRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sMoment) Likes(ctx context.Context, req *v1.LikesReq) (*v1.LikesRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sMoment) News(ctx context.Context, req *v1.NewsReq) (*v1.NewsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sMoment) NewsDetail(ctx context.Context, req *v1.NewsDetailReq) (*v1.NewsDetailRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
