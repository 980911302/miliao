// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// VipUsageRecords is the golang structure for table vip_usage_records.
type VipUsageRecords struct {
	Id           int64       `json:"id"           orm:"id"             ` //
	UserId       int64       `json:"userId"       orm:"user_id"        ` //
	TargetUserId int64       `json:"targetUserId" orm:"target_user_id" ` //
	Action       string      `json:"action"       orm:"action"         ` //
	ResourceId   int64       `json:"resourceId"   orm:"resource_id"    ` //
	UsageDate    *gtime.Time `json:"usageDate"    orm:"usage_date"     ` //
	Refunded     bool        `json:"refunded"     orm:"refunded"       ` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"     ` //
}
