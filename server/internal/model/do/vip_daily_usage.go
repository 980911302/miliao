// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// VipDailyUsage is the golang structure of table vip_daily_usage for DAO operations like Where/Data.
type VipDailyUsage struct {
	g.Meta         `orm:"table:vip_daily_usage, do:true"`
	Id             any         //
	UserId         any         //
	UsageDate      *gtime.Time //
	WechatUsed     any         //
	ChatUsed       any         //
	VideoUsed      any         //
	FemaleChatUsed any         //
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
	WechatGranted  any         //
	ChatGranted    any         //
	VideoGranted   any         //
}
