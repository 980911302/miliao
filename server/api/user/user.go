// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package user

import (
	"context"

	"server/api/user/v1"
)

type IUserV1 interface {
	OnboardBasic(ctx context.Context, req *v1.OnboardBasicReq) (res *v1.OnboardBasicRes, err error)
	OnboardCharm(ctx context.Context, req *v1.OnboardCharmReq) (res *v1.OnboardCharmRes, err error)
	Me(ctx context.Context, req *v1.MeReq) (res *v1.MeRes, err error)
	UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (res *v1.UpdateProfileRes, err error)
	Detail(ctx context.Context, req *v1.DetailReq) (res *v1.DetailRes, err error)
	BindWechat(ctx context.Context, req *v1.BindWechatReq) (res *v1.BindWechatRes, err error)
	UnbindWechat(ctx context.Context, req *v1.UnbindWechatReq) (res *v1.UnbindWechatRes, err error)
	UnlockWechat(ctx context.Context, req *v1.UnlockWechatReq) (res *v1.UnlockWechatRes, err error)
	Photos(ctx context.Context, req *v1.PhotosReq) (res *v1.PhotosRes, err error)
	AddPhotos(ctx context.Context, req *v1.AddPhotosReq) (res *v1.AddPhotosRes, err error)
	DeletePhoto(ctx context.Context, req *v1.DeletePhotoReq) (res *v1.DeletePhotoRes, err error)
	Videos(ctx context.Context, req *v1.VideosReq) (res *v1.VideosRes, err error)
	AddVideo(ctx context.Context, req *v1.AddVideoReq) (res *v1.AddVideoRes, err error)
	DeleteVideo(ctx context.Context, req *v1.DeleteVideoReq) (res *v1.DeleteVideoRes, err error)
	PlayVideo(ctx context.Context, req *v1.PlayVideoReq) (res *v1.PlayVideoRes, err error)
	Follow(ctx context.Context, req *v1.FollowReq) (res *v1.FollowRes, err error)
	Unfollow(ctx context.Context, req *v1.UnfollowReq) (res *v1.UnfollowRes, err error)
	Following(ctx context.Context, req *v1.FollowingReq) (res *v1.FollowingRes, err error)
	Fans(ctx context.Context, req *v1.FansReq) (res *v1.FansRes, err error)
	Visitors(ctx context.Context, req *v1.VisitorsReq) (res *v1.VisitorsRes, err error)
	Interactions(ctx context.Context, req *v1.InteractionsReq) (res *v1.InteractionsRes, err error)
	Privacy(ctx context.Context, req *v1.PrivacyReq) (res *v1.PrivacyRes, err error)
	UpdatePrivacy(ctx context.Context, req *v1.UpdatePrivacyReq) (res *v1.UpdatePrivacyRes, err error)
}
