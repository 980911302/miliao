// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Moments is the golang structure for table moments.
type Moments struct {
	Id        int64       `json:"id"        orm:"id"         ` //
	UserId    int64       `json:"userId"    orm:"user_id"    ` //
	Kind      string      `json:"kind"      orm:"kind"       ` //
	Content   string      `json:"content"   orm:"content"    ` //
	MediaKeys string      `json:"mediaKeys" orm:"media_keys" ` //
	CoverKey  string      `json:"coverKey"  orm:"cover_key"  ` //
	City      string      `json:"city"      orm:"city"       ` //
	IpRegion  string      `json:"ipRegion"  orm:"ip_region"  ` //
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
