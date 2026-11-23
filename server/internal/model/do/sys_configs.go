// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysConfigs is the golang structure of table sys_configs for DAO operations like Where/Data.
type SysConfigs struct {
	g.Meta      `orm:"table:sys_configs, do:true"`
	Key         any         //
	Value       any         //
	Description any         //
	IsPublic    any         //
	Revision    any         //
	UpdatedBy   any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
