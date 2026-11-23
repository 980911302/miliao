// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserMemberships is the golang structure for table user_memberships.
type UserMemberships struct {
	Id          int64       `json:"id"          orm:"id"           ` //
	UserId      int64       `json:"userId"      orm:"user_id"      ` //
	Tier        string      `json:"tier"        orm:"tier"         ` //
	ExpiresAt   *gtime.Time `json:"expiresAt"   orm:"expires_at"   ` //
	IsPermanent bool        `json:"isPermanent" orm:"is_permanent" ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   ` //
}
