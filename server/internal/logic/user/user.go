package user

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/user/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sUser struct{}

func init() { service.RegisterUser(&sUser{}) }
func (s *sUser) OnboardBasic(ctx context.Context, req *v1.OnboardBasicReq) (*v1.OnboardBasicRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) OnboardCharm(ctx context.Context, req *v1.OnboardCharmReq) (*v1.OnboardCharmRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Me(ctx context.Context, req *v1.MeReq) (*v1.MeRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (*v1.UpdateProfileRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) BindWechat(ctx context.Context, req *v1.BindWechatReq) (*v1.BindWechatRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) UnbindWechat(ctx context.Context, req *v1.UnbindWechatReq) (*v1.UnbindWechatRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) UnlockWechat(ctx context.Context, req *v1.UnlockWechatReq) (*v1.UnlockWechatRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Photos(ctx context.Context, req *v1.PhotosReq) (*v1.PhotosRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) AddPhotos(ctx context.Context, req *v1.AddPhotosReq) (*v1.AddPhotosRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) DeletePhoto(ctx context.Context, req *v1.DeletePhotoReq) (*v1.DeletePhotoRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Videos(ctx context.Context, req *v1.VideosReq) (*v1.VideosRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) AddVideo(ctx context.Context, req *v1.AddVideoReq) (*v1.AddVideoRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) DeleteVideo(ctx context.Context, req *v1.DeleteVideoReq) (*v1.DeleteVideoRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) PlayVideo(ctx context.Context, req *v1.PlayVideoReq) (*v1.PlayVideoRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Follow(ctx context.Context, req *v1.FollowReq) (*v1.FollowRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Unfollow(ctx context.Context, req *v1.UnfollowReq) (*v1.UnfollowRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Following(ctx context.Context, req *v1.FollowingReq) (*v1.FollowingRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Fans(ctx context.Context, req *v1.FansReq) (*v1.FansRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Visitors(ctx context.Context, req *v1.VisitorsReq) (*v1.VisitorsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Interactions(ctx context.Context, req *v1.InteractionsReq) (*v1.InteractionsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) Privacy(ctx context.Context, req *v1.PrivacyReq) (*v1.PrivacyRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sUser) UpdatePrivacy(ctx context.Context, req *v1.UpdatePrivacyReq) (*v1.UpdatePrivacyRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
