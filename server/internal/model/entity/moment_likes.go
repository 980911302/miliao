// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// MomentLikes is the golang structure for table moment_likes.
type MomentLikes struct {
	Id        int64       `json:"id"        orm:"id"         ` //
	MomentId  int64       `json:"momentId"  orm:"moment_id"  ` //
	UserId    int64       `json:"userId"    orm:"user_id"    ` //
	IsRead    bool        `json:"isRead"    orm:"is_read"    ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
