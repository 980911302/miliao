// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// VipUsageRecords is the golang structure of table vip_usage_records for DAO operations like Where/Data.
type VipUsageRecords struct {
	g.Meta       `orm:"table:vip_usage_records, do:true"`
	Id           any         //
	UserId       any         //
	TargetUserId any         //
	Action       any         //
	ResourceId   any         //
	UsageDate    *gtime.Time //
	Refunded     any         //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
