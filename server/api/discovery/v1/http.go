package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type UsersReq struct {
	g.Meta `path:"/app/v1/discovery/users" method:"get" tags:"Discovery" summary:"同城推荐新人三榜及会员高级筛选" security:"AppJWT"`
	Tab    string `json:"tab" v:"required|in:nearby,recommended,new" dc:"榜单"`
	City   string `json:"city" v:"max-length:64" dc:"高级筛选城市"`
	Sex    string `json:"sex" v:"in:male,female" dc:"高级筛选性别"`
	shared.Page
}
type UsersRes struct {
	Items []shared.UserCard `json:"items" dc:"分页数据"`
	Total int               `json:"total" dc:"总数"`
}
