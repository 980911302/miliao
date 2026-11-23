// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/user/v1"
)

type (
	IUser interface {
		OnboardBasic(ctx context.Context, req *v1.OnboardBasicReq) (*v1.OnboardBasicRes, error)
		OnboardCharm(ctx context.Context, req *v1.OnboardCharmReq) (*v1.OnboardCharmRes, error)
		Me(ctx context.Context, req *v1.MeReq) (*v1.MeRes, error)
		UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (*v1.UpdateProfileRes, error)
		Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error)
		BindWechat(ctx context.Context, req *v1.BindWechatReq) (*v1.BindWechatRes, error)
		UnbindWechat(ctx context.Context, req *v1.UnbindWechatReq) (*v1.UnbindWechatRes, error)
		UnlockWechat(ctx context.Context, req *v1.UnlockWechatReq) (*v1.UnlockWechatRes, error)
		Photos(ctx context.Context, req *v1.PhotosReq) (*v1.PhotosRes, error)
		AddPhotos(ctx context.Context, req *v1.AddPhotosReq) (*v1.AddPhotosRes, error)
		DeletePhoto(ctx context.Context, req *v1.DeletePhotoReq) (*v1.DeletePhotoRes, error)
		Videos(ctx context.Context, req *v1.VideosReq) (*v1.VideosRes, error)
		AddVideo(ctx context.Context, req *v1.AddVideoReq) (*v1.AddVideoRes, error)
		DeleteVideo(ctx context.Context, req *v1.DeleteVideoReq) (*v1.DeleteVideoRes, error)
		PlayVideo(ctx context.Context, req *v1.PlayVideoReq) (*v1.PlayVideoRes, error)
		Follow(ctx context.Context, req *v1.FollowReq) (*v1.FollowRes, error)
		Unfollow(ctx context.Context, req *v1.UnfollowReq) (*v1.UnfollowRes, error)
		Following(ctx context.Context, req *v1.FollowingReq) (*v1.FollowingRes, error)
		Fans(ctx context.Context, req *v1.FansReq) (*v1.FansRes, error)
		Visitors(ctx context.Context, req *v1.VisitorsReq) (*v1.VisitorsRes, error)
		Interactions(ctx context.Context, req *v1.InteractionsReq) (*v1.InteractionsRes, error)
		Privacy(ctx context.Context, req *v1.PrivacyReq) (*v1.PrivacyRes, error)
		UpdatePrivacy(ctx context.Context, req *v1.UpdatePrivacyReq) (*v1.UpdatePrivacyRes, error)
	}
)

var (
	localUser IUser
)

func User() IUser {
	if localUser == nil {
		panic("implement not found for interface IUser, forgot register?")
	}
	return localUser
}

func RegisterUser(i IUser) {
	localUser = i
}
