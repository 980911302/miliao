package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type ProductsReq struct {
	g.Meta `path:"/app/v1/vip/products" method:"get" tags:"Vip" summary:"双档会员商品与独立每日配额" security:"AppJWT"`
}
type ProductsRes struct {
	Products []shared.Product    `json:"products" dc:"套餐"`
	Tiers    []shared.TierConfig `json:"tiers" dc:"等级权益配置"`
}
type StatusReq struct {
	g.Meta `path:"/app/v1/vip/status" method:"get" tags:"Vip" summary:"双档会员有效期与相加配额" security:"AppJWT"`
}
type StatusRes struct {
	Memberships []shared.Membership `json:"memberships" dc:"各档独立权益"`
	Quota       shared.Quota        `json:"quota" dc:"当日剩余额度"`
}
type AuthorizeReq struct {
	g.Meta       `path:"/app/v1/vip/authorize" method:"post" tags:"Vip" summary:"权限预检不扣费" security:"AppJWT"`
	Action       string `json:"action" v:"required|in:wechat,chat,video,dynamic,filter,visitor" dc:"权限动作"`
	TargetUserID int64  `json:"targetUserId" v:"min:1" dc:"目标用户"`
}
type AuthorizeRes struct {
	Allowed              bool `json:"allowed" dc:"是否允许"`
	ConfirmationRequired bool `json:"confirmationRequired" dc:"是否需要扣次确认"`
	Remaining            int  `json:"remaining" dc:"剩余次数"`
	Code                 int  `json:"code" dc:"权限拒绝业务码"`
}
