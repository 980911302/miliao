// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserMemberships is the golang structure of table user_memberships for DAO operations like Where/Data.
type UserMemberships struct {
	g.Meta      `orm:"table:user_memberships, do:true"`
	Id          any         //
	UserId      any         //
	Tier        any         //
	ExpiresAt   *gtime.Time //
	IsPermanent any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
