// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ProfileVisits is the golang structure of table profile_visits for DAO operations like Where/Data.
type ProfileVisits struct {
	g.Meta        `orm:"table:profile_visits, do:true"`
	Id            any         //
	UserId        any         //
	VisitorUserId any         //
	VisitCount    any         //
	LastVisitedAt *gtime.Time //
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
}
