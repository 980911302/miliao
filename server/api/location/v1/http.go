package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type ReportReq struct {
	g.Meta    `path:"/app/v1/location" method:"post" tags:"Location" summary:"上报GPS并沉淀跨城轨迹" security:"AppJWT"`
	Latitude  float64 `json:"latitude" v:"required|between:-90,90" dc:"纬度"`
	Longitude float64 `json:"longitude" v:"required|between:-180,180" dc:"经度"`
}
type ReportRes struct {
	City     string `json:"city" dc:"解析城市"`
	Address  string `json:"address" dc:"详细地址"`
	IPRegion string `json:"ipRegion" dc:"IP属地"`
}
type HistoryReq struct {
	g.Meta `path:"/app/v1/users/{userId}/locations" method:"get" tags:"Location" summary:"按城市去重地点足迹受SVIP隐私保护" security:"AppJWT"`
	UserID int64 `json:"userId" v:"required|min:1" dc:"目标用户ID"`
}
type HistoryRes struct {
	Items  []shared.Location `json:"items" dc:"分页数据"`
	Total  int               `json:"total" dc:"总数"`
	Hidden bool              `json:"hidden" dc:"是否隐私隐藏"`
}
type POISearchReq struct {
	g.Meta    `path:"/app/v1/location/pois" method:"get" tags:"Location" summary:"关键词及周边地点搜索" security:"AppJWT"`
	Keyword   string  `json:"keyword" v:"max-length:64" dc:"关键词"`
	City      string  `json:"city" v:"max-length:64" dc:"城市"`
	Latitude  float64 `json:"latitude" v:"between:-90,90" dc:"纬度"`
	Longitude float64 `json:"longitude" v:"between:-180,180" dc:"经度"`
	shared.Page
}
type POISearchRes struct {
	Items []POI `json:"items" dc:"分页数据"`
	Total int   `json:"total" dc:"总数"`
}
type CitiesReq struct {
	g.Meta `path:"/app/v1/public/location/cities" method:"get" tags:"Location" summary:"全国城市字母索引"`
}
type CitiesRes struct {
	Items []City `json:"items" dc:"城市索引"`
}
type POI struct {
	Name      string  `json:"name" dc:"地点名"`
	Address   string  `json:"address" dc:"地址"`
	City      string  `json:"city" dc:"城市"`
	Latitude  float64 `json:"latitude" dc:"纬度"`
	Longitude float64 `json:"longitude" dc:"经度"`
}
type City struct {
	Code    string `json:"code" dc:"城市编码"`
	Name    string `json:"name" dc:"城市名"`
	Initial string `json:"initial" dc:"拼音首字母"`
}
