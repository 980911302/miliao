// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserDevices is the golang structure of table user_devices for DAO operations like Where/Data.
type UserDevices struct {
	g.Meta       `orm:"table:user_devices, do:true"`
	Id           any         //
	UserId       any         //
	DeviceId     any         //
	PushToken    any         //
	Platform     any         //
	LastActiveAt *gtime.Time //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
