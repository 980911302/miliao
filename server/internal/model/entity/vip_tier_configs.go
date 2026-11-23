// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// VipTierConfigs is the golang structure for table vip_tier_configs.
type VipTierConfigs struct {
	Tier        string      `json:"tier"        orm:"tier"         ` //
	WechatQuota int         `json:"wechatQuota" orm:"wechat_quota" ` //
	ChatQuota   int         `json:"chatQuota"   orm:"chat_quota"   ` //
	VideoQuota  int         `json:"videoQuota"  orm:"video_quota"  ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   ` //
}
