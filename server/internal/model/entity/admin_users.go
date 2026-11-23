// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminUsers is the golang structure for table admin_users.
type AdminUsers struct {
	Id           int64       `json:"id"           orm:"id"            ` //
	Username     string      `json:"username"     orm:"username"      ` //
	PasswordHash string      `json:"passwordHash" orm:"password_hash" ` //
	RoleId       int64       `json:"roleId"       orm:"role_id"       ` //
	Status       string      `json:"status"       orm:"status"        ` //
	TokenVersion int         `json:"tokenVersion" orm:"token_version" ` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    ` //
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    ` //
}
