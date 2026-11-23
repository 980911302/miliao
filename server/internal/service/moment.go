// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/moment/v1"
)

type (
	IMoment interface {
		List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error)
		Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error)
		Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error)
		Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error)
		Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error)
		Like(ctx context.Context, req *v1.LikeReq) (*v1.LikeRes, error)
		Unlike(ctx context.Context, req *v1.UnlikeReq) (*v1.UnlikeRes, error)
		Likes(ctx context.Context, req *v1.LikesReq) (*v1.LikesRes, error)
		News(ctx context.Context, req *v1.NewsReq) (*v1.NewsRes, error)
		NewsDetail(ctx context.Context, req *v1.NewsDetailReq) (*v1.NewsDetailRes, error)
	}
)

var (
	localMoment IMoment
)

func Moment() IMoment {
	if localMoment == nil {
		panic("implement not found for interface IMoment, forgot register?")
	}
	return localMoment
}

func RegisterMoment(i IMoment) {
	localMoment = i
}
