// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserDevices is the golang structure for table user_devices.
type UserDevices struct {
	Id           int64       `json:"id"           orm:"id"             ` //
	UserId       int64       `json:"userId"       orm:"user_id"        ` //
	DeviceId     string      `json:"deviceId"     orm:"device_id"      ` //
	PushToken    string      `json:"pushToken"    orm:"push_token"     ` //
	Platform     string      `json:"platform"     orm:"platform"       ` //
	LastActiveAt *gtime.Time `json:"lastActiveAt" orm:"last_active_at" ` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"     ` //
}
