// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminUsers is the golang structure of table admin_users for DAO operations like Where/Data.
type AdminUsers struct {
	g.Meta       `orm:"table:admin_users, do:true"`
	Id           any         //
	Username     any         //
	PasswordHash any         //
	RoleId       any         //
	Status       any         //
	TokenVersion any         //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
