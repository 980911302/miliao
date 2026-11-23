// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SystemNotifications is the golang structure of table system_notifications for DAO operations like Where/Data.
type SystemNotifications struct {
	g.Meta    `orm:"table:system_notifications, do:true"`
	Id        any         //
	UserId    any         //
	Title     any         //
	Content   any         //
	IsRead    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
