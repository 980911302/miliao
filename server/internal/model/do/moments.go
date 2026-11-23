// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Moments is the golang structure of table moments for DAO operations like Where/Data.
type Moments struct {
	g.Meta    `orm:"table:moments, do:true"`
	Id        any         //
	UserId    any         //
	Kind      any         //
	Content   any         //
	MediaKeys any         //
	CoverKey  any         //
	City      any         //
	IpRegion  any         //
	DeletedAt *gtime.Time //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
