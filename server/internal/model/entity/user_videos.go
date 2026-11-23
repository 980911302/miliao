// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserVideos is the golang structure for table user_videos.
type UserVideos struct {
	Id           int64       `json:"id"           orm:"id"            ` //
	UserId       int64       `json:"userId"       orm:"user_id"       ` //
	ObjectKey    string      `json:"objectKey"    orm:"object_key"    ` //
	CoverKey     string      `json:"coverKey"     orm:"cover_key"     ` //
	SizeBytes    int64       `json:"sizeBytes"    orm:"size_bytes"    ` //
	Status       string      `json:"status"       orm:"status"        ` //
	ReviewReason string      `json:"reviewReason" orm:"review_reason" ` //
	ReviewedBy   int64       `json:"reviewedBy"   orm:"reviewed_by"   ` //
	DeletedAt    *gtime.Time `json:"deletedAt"    orm:"deleted_at"    ` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    ` //
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    ` //
}
