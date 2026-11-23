package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type ListReq struct {
	g.Meta `path:"/app/v1/blacklist" method:"get" tags:"Blacklist" summary:"小黑屋列表" security:"AppJWT"`
	shared.Page
}
type ListRes struct {
	Items []shared.UserCard `json:"items" dc:"分页数据"`
	Total int               `json:"total" dc:"总数"`
}
type AddReq struct {
	g.Meta `path:"/app/v1/blacklist" method:"post" tags:"Blacklist" summary:"拉黑用户" security:"AppJWT"`
	UserID int64 `json:"userId" v:"required|min:1" dc:"目标用户ID"`
}
type AddRes struct {
}
type RemoveReq struct {
	g.Meta `path:"/app/v1/blacklist/{userId}" method:"delete" tags:"Blacklist" summary:"移出小黑屋恢复可见和聊天" security:"AppJWT"`
	UserID int64 `json:"userId" v:"required|min:1" dc:"目标用户ID"`
}
type RemoveRes struct {
}
