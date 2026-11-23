package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type CreateReq struct {
	g.Meta       `path:"/app/v1/reports" method:"post" tags:"Report" summary:"举报投诉" security:"AppJWT"`
	TargetUserID int64    `json:"targetUserId" v:"required|min:1" dc:"被举报人"`
	ResourceType string   `json:"resourceType" v:"required|in:user,moment,video,invitation,message,wechat" dc:"举报资源类型"`
	ResourceID   int64    `json:"resourceId" v:"min:1" dc:"资源ID"`
	Content      string   `json:"content" v:"required|length:1,2000" dc:"投诉内容"`
	EvidenceKeys []string `json:"evidenceKeys" v:"length:0,9" dc:"截图证据"`
}
type CreateRes struct {
	ID int64 `json:"id" dc:"投诉ID"`
}
type MineReq struct {
	g.Meta `path:"/app/v1/user/reports" method:"get" tags:"Report" summary:"我的投诉处理进展" security:"AppJWT"`
	shared.Page
}
type MineRes struct {
	Items []shared.Report `json:"items" dc:"分页数据"`
	Total int             `json:"total" dc:"总数"`
}
