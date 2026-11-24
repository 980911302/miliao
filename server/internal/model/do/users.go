// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Users is the golang structure of table users for DAO operations like Where/Data.
type Users struct {
	g.Meta       `orm:"table:users, do:true"`
	Id           any         //
	Phone        any         //
	PasswordHash any         //
	Status       any         //
	TokenVersion any         //
	LastLoginAt  *gtime.Time //
	LastIp       any         //
	IpRegion     any         //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
	LastActiveAt *gtime.Time //
}
