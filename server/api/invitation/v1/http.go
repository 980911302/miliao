package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type ListReq struct {
	g.Meta `path:"/app/v1/invitations" method:"get" tags:"Invitation" summary:"五场景邀约卡片流" security:"AppJWT"`
	Scene  string `json:"scene" v:"in:travel,karaoke,tea,movie,game" dc:"场景"`
	shared.Page
}
type ListRes struct {
	Items []shared.Invitation `json:"items" dc:"分页数据"`
	Total int                 `json:"total" dc:"总数"`
}
type MineReq struct {
	g.Meta `path:"/app/v1/user/invitations" method:"get" tags:"Invitation" summary:"我的邀约" security:"AppJWT"`
	Scene  string `json:"scene" v:"in:travel,karaoke,tea,movie,game" dc:"场景"`
	shared.Page
}
type MineRes struct {
	Items []shared.Invitation `json:"items" dc:"分页数据"`
	Total int                 `json:"total" dc:"总数"`
}
type CreateReq struct {
	g.Meta          `path:"/app/v1/invitations" method:"post" tags:"Invitation" summary:"发布线下邀约" security:"AppJWT"`
	Scene           string  `json:"scene" v:"required|in:travel,karaoke,tea,movie,game" dc:"场景"`
	OriginCity      string  `json:"originCity" v:"required|max-length:64" dc:"出发城市"`
	DestinationCity string  `json:"destinationCity" v:"required|max-length:64" dc:"目的城市"`
	StartsOn        string  `json:"startsOn" v:"required|date" dc:"起始日期"`
	EndsOn          string  `json:"endsOn" v:"required|date" dc:"结束日期"`
	Plan            string  `json:"plan" v:"required|max-length:2000" dc:"活动描述"`
	POIName         string  `json:"poiName" v:"required|max-length:200" dc:"活动地点"`
	Latitude        float64 `json:"latitude" v:"between:-90,90" dc:"纬度"`
	Longitude       float64 `json:"longitude" v:"between:-180,180" dc:"经度"`
}
type CreateRes struct {
	ID int64 `json:"id" dc:"邀约ID"`
}
type DetailReq struct {
	g.Meta `path:"/app/v1/invitations/{id}" method:"get" tags:"Invitation" summary:"邀约详情" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type DetailRes struct {
	Invitation shared.Invitation `json:"invitation" dc:"邀约"`
}
type DeleteReq struct {
	g.Meta `path:"/app/v1/invitations/{id}" method:"delete" tags:"Invitation" summary:"删除本人邀约" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type DeleteRes struct {
}
