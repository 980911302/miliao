// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Users is the golang structure for table users.
type Users struct {
	Id           int64       `json:"id"           orm:"id"             ` //
	Phone        string      `json:"phone"        orm:"phone"          ` //
	PasswordHash string      `json:"passwordHash" orm:"password_hash"  ` //
	Status       string      `json:"status"       orm:"status"         ` //
	TokenVersion int         `json:"tokenVersion" orm:"token_version"  ` //
	LastLoginAt  *gtime.Time `json:"lastLoginAt"  orm:"last_login_at"  ` //
	LastIp       string      `json:"lastIp"       orm:"last_ip"        ` //
	IpRegion     string      `json:"ipRegion"     orm:"ip_region"      ` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"     ` //
	LastActiveAt *gtime.Time `json:"lastActiveAt" orm:"last_active_at" ` //
}
