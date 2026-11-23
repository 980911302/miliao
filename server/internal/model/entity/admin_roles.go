// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminRoles is the golang structure for table admin_roles.
type AdminRoles struct {
	Id          int64       `json:"id"          orm:"id"          ` //
	Name        string      `json:"name"        orm:"name"        ` //
	Permissions string      `json:"permissions" orm:"permissions" ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  ` //
}
