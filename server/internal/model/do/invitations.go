// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Invitations is the golang structure of table invitations for DAO operations like Where/Data.
type Invitations struct {
	g.Meta          `orm:"table:invitations, do:true"`
	Id              any         //
	UserId          any         //
	Scene           any         //
	OriginCity      any         //
	DestinationCity any         //
	StartsOn        *gtime.Time //
	EndsOn          *gtime.Time //
	Plan            any         //
	PoiName         any         //
	Latitude        any         //
	Longitude       any         //
	DeletedAt       *gtime.Time //
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
}
