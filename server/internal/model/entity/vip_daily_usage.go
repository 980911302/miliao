// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// VipDailyUsage is the golang structure for table vip_daily_usage.
type VipDailyUsage struct {
	Id             int64       `json:"id"             orm:"id"               ` //
	UserId         int64       `json:"userId"         orm:"user_id"          ` //
	UsageDate      *gtime.Time `json:"usageDate"      orm:"usage_date"       ` //
	WechatUsed     int         `json:"wechatUsed"     orm:"wechat_used"      ` //
	ChatUsed       int         `json:"chatUsed"       orm:"chat_used"        ` //
	VideoUsed      int         `json:"videoUsed"      orm:"video_used"       ` //
	FemaleChatUsed int         `json:"femaleChatUsed" orm:"female_chat_used" ` //
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"       ` //
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"       ` //
	WechatGranted  int         `json:"wechatGranted"  orm:"wechat_granted"   ` //
	ChatGranted    int         `json:"chatGranted"    orm:"chat_granted"     ` //
	VideoGranted   int         `json:"videoGranted"   orm:"video_granted"    ` //
}
