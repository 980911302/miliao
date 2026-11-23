// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package moment

import (
	"context"

	"server/api/moment/v1"
)

type IMomentV1 interface {
	List(ctx context.Context, req *v1.ListReq) (res *v1.ListRes, err error)
	Mine(ctx context.Context, req *v1.MineReq) (res *v1.MineRes, err error)
	Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error)
	Detail(ctx context.Context, req *v1.DetailReq) (res *v1.DetailRes, err error)
	Delete(ctx context.Context, req *v1.DeleteReq) (res *v1.DeleteRes, err error)
	Like(ctx context.Context, req *v1.LikeReq) (res *v1.LikeRes, err error)
	Unlike(ctx context.Context, req *v1.UnlikeReq) (res *v1.UnlikeRes, err error)
	Likes(ctx context.Context, req *v1.LikesReq) (res *v1.LikesRes, err error)
	News(ctx context.Context, req *v1.NewsReq) (res *v1.NewsRes, err error)
	NewsDetail(ctx context.Context, req *v1.NewsDetailReq) (res *v1.NewsDetailRes, err error)
}
