// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminRoles is the golang structure of table admin_roles for DAO operations like Where/Data.
type AdminRoles struct {
	g.Meta      `orm:"table:admin_roles, do:true"`
	Id          any         //
	Name        any         //
	Permissions any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
