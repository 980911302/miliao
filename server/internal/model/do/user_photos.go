// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserPhotos is the golang structure of table user_photos for DAO operations like Where/Data.
type UserPhotos struct {
	g.Meta        `orm:"table:user_photos, do:true"`
	Id            any         //
	UserId        any         //
	ObjectKey     any         //
	IsFaceMatched any         //
	FaceScore     any         //
	DeletedAt     *gtime.Time //
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
}
