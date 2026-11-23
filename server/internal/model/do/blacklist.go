// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Blacklist is the golang structure of table blacklist for DAO operations like Where/Data.
type Blacklist struct {
	g.Meta       `orm:"table:blacklist, do:true"`
	Id           any         //
	UserId       any         //
	TargetUserId any         //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
