// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserLocations is the golang structure of table user_locations for DAO operations like Where/Data.
type UserLocations struct {
	g.Meta    `orm:"table:user_locations, do:true"`
	Id        any         //
	UserId    any         //
	Latitude  any         //
	Longitude any         //
	City      any         //
	Address   any         //
	IsCurrent any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
