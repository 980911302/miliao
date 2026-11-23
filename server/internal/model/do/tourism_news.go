// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TourismNews is the golang structure of table tourism_news for DAO operations like Where/Data.
type TourismNews struct {
	g.Meta    `orm:"table:tourism_news, do:true"`
	Id        any         //
	Title     any         //
	CoverKey  any         //
	Content   any         //
	Published any         //
	AuthorId  any         //
	DeletedAt *gtime.Time //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
