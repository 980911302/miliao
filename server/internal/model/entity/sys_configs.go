// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysConfigs is the golang structure for table sys_configs.
type SysConfigs struct {
	Key         string      `json:"key"         orm:"key"         ` //
	Value       string      `json:"value"       orm:"value"       ` //
	Description string      `json:"description" orm:"description" ` //
	IsPublic    bool        `json:"isPublic"    orm:"is_public"   ` //
	Revision    int64       `json:"revision"    orm:"revision"    ` //
	UpdatedBy   int64       `json:"updatedBy"   orm:"updated_by"  ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  ` //
}
