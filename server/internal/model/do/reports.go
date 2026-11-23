// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Reports is the golang structure of table reports for DAO operations like Where/Data.
type Reports struct {
	g.Meta       `orm:"table:reports, do:true"`
	Id           any         //
	UserId       any         //
	TargetUserId any         //
	ResourceType any         //
	ResourceId   any         //
	Content      any         //
	EvidenceKeys any         //
	Status       any         //
	Resolution   any         //
	HandledBy    any         //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
