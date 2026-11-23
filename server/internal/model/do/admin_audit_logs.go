// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminAuditLogs is the golang structure of table admin_audit_logs for DAO operations like Where/Data.
type AdminAuditLogs struct {
	g.Meta    `orm:"table:admin_audit_logs, do:true"`
	Id        any         //
	AdminId   any         //
	Action    any         //
	Resource  any         //
	Detail    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
