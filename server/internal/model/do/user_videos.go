// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserVideos is the golang structure of table user_videos for DAO operations like Where/Data.
type UserVideos struct {
	g.Meta       `orm:"table:user_videos, do:true"`
	Id           any         //
	UserId       any         //
	ObjectKey    any         //
	CoverKey     any         //
	SizeBytes    any         //
	Status       any         //
	ReviewReason any         //
	ReviewedBy   any         //
	DeletedAt    *gtime.Time //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
