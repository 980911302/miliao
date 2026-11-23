// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BannedDevices is the golang structure for table banned_devices.
type BannedDevices struct {
	DeviceId  string      `json:"deviceId"  orm:"device_id"  ` //
	Reason    string      `json:"reason"    orm:"reason"     ` //
	AdminId   int64       `json:"adminId"   orm:"admin_id"   ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
