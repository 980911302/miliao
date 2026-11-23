package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type ListReq struct {
	g.Meta `path:"/app/v1/moments" method:"get" tags:"Moment" summary:"附近与全国动态流" security:"AppJWT"`
	Scope  string `json:"scope" v:"in:nearby,all" dc:"动态范围"`
	UserID int64  `json:"userId" v:"min:1" dc:"指定用户"`
	shared.Page
}
type ListRes struct {
	Items []shared.Moment `json:"items" dc:"分页数据"`
	Total int             `json:"total" dc:"总数"`
}
type MineReq struct {
	g.Meta `path:"/app/v1/user/moments" method:"get" tags:"Moment" summary:"我的动态" security:"AppJWT"`
	Scope  string `json:"scope" v:"in:nearby,all" dc:"动态范围"`
	UserID int64  `json:"userId" v:"min:1" dc:"指定用户"`
	shared.Page
}
type MineRes struct {
	Items []shared.Moment `json:"items" dc:"分页数据"`
	Total int             `json:"total" dc:"总数"`
}
type CreateReq struct {
	g.Meta    `path:"/app/v1/moments" method:"post" tags:"Moment" summary:"会员发布动态" security:"AppJWT"`
	Kind      string   `json:"kind" v:"required|in:text,image,video" dc:"发布类型"`
	Content   string   `json:"content" v:"max-length:2000" dc:"正文"`
	MediaKeys []string `json:"mediaKeys" v:"length:0,9" dc:"最多九图或单视频对象键"`
}
type CreateRes struct {
	ID int64 `json:"id" dc:"动态ID"`
}
type DetailReq struct {
	g.Meta `path:"/app/v1/moments/{id}" method:"get" tags:"Moment" summary:"动态详情" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type DetailRes struct {
	Moment shared.Moment `json:"moment" dc:"动态"`
}
type DeleteReq struct {
	g.Meta `path:"/app/v1/moments/{id}" method:"delete" tags:"Moment" summary:"软删除本人动态" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type DeleteRes struct {
}
type LikeReq struct {
	g.Meta `path:"/app/v1/moments/{id}/like" method:"post" tags:"Moment" summary:"点赞" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type LikeRes struct {
}
type UnlikeReq struct {
	g.Meta `path:"/app/v1/moments/{id}/like" method:"delete" tags:"Moment" summary:"取消点赞" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type UnlikeRes struct {
}
type LikesReq struct {
	g.Meta `path:"/app/v1/user/like-notifications" method:"get" tags:"Moment" summary:"获赞提醒并清零未读" security:"AppJWT"`
	shared.Page
}
type LikesRes struct {
	Items []LikeNotification `json:"items" dc:"分页数据"`
	Total int                `json:"total" dc:"总数"`
}
type NewsReq struct {
	g.Meta `path:"/app/v1/tourism/news" method:"get" tags:"Moment" summary:"旅游资讯列表" security:"AppJWT"`
	shared.Page
}
type NewsRes struct {
	Items []shared.News `json:"items" dc:"分页数据"`
	Total int           `json:"total" dc:"总数"`
}
type NewsDetailReq struct {
	g.Meta `path:"/app/v1/tourism/news/{id}" method:"get" tags:"Moment" summary:"旅游资讯富文本详情" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type NewsDetailRes struct {
	News shared.News `json:"news" dc:"旅游资讯"`
}
type LikeNotification struct {
	ID        int64           `json:"id" dc:"点赞通知ID"`
	User      shared.UserCard `json:"user" dc:"点赞用户"`
	MomentID  int64           `json:"momentId" dc:"动态ID"`
	CreatedAt int64           `json:"createdAt" dc:"点赞时间"`
}
