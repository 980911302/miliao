// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// MomentLikes is the golang structure of table moment_likes for DAO operations like Where/Data.
type MomentLikes struct {
	g.Meta    `orm:"table:moment_likes, do:true"`
	Id        any         //
	MomentId  any         //
	UserId    any         //
	IsRead    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
