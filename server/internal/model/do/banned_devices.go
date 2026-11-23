// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// BannedDevices is the golang structure of table banned_devices for DAO operations like Where/Data.
type BannedDevices struct {
	g.Meta    `orm:"table:banned_devices, do:true"`
	DeviceId  any         //
	Reason    any         //
	AdminId   any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
