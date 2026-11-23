// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Follows is the golang structure of table follows for DAO operations like Where/Data.
type Follows struct {
	g.Meta       `orm:"table:follows, do:true"`
	Id           any         //
	UserId       any         //
	TargetUserId any         //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
