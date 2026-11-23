// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// WechatUnlocks is the golang structure for table wechat_unlocks.
type WechatUnlocks struct {
	Id           int64       `json:"id"           orm:"id"             ` //
	UserId       int64       `json:"userId"       orm:"user_id"        ` //
	TargetUserId int64       `json:"targetUserId" orm:"target_user_id" ` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"     ` //
}
