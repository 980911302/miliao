// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserPhotos is the golang structure for table user_photos.
type UserPhotos struct {
	Id            int64       `json:"id"            orm:"id"              ` //
	UserId        int64       `json:"userId"        orm:"user_id"         ` //
	ObjectKey     string      `json:"objectKey"     orm:"object_key"      ` //
	IsFaceMatched bool        `json:"isFaceMatched" orm:"is_face_matched" ` //
	FaceScore     float64     `json:"faceScore"     orm:"face_score"      ` //
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"      ` //
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"      ` //
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"      ` //
}
