// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminAuditLogs is the golang structure for table admin_audit_logs.
type AdminAuditLogs struct {
	Id        int64       `json:"id"        orm:"id"         ` //
	AdminId   int64       `json:"adminId"   orm:"admin_id"   ` //
	Action    string      `json:"action"    orm:"action"     ` //
	Resource  string      `json:"resource"  orm:"resource"   ` //
	Detail    string      `json:"detail"    orm:"detail"     ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
