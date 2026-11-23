// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// VipTierConfigs is the golang structure of table vip_tier_configs for DAO operations like Where/Data.
type VipTierConfigs struct {
	g.Meta      `orm:"table:vip_tier_configs, do:true"`
	Tier        any         //
	WechatQuota any         //
	ChatQuota   any         //
	VideoQuota  any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
