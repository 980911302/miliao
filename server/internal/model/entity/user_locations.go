// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserLocations is the golang structure for table user_locations.
type UserLocations struct {
	Id        int64       `json:"id"        orm:"id"         ` //
	UserId    int64       `json:"userId"    orm:"user_id"    ` //
	Latitude  float64     `json:"latitude"  orm:"latitude"   ` //
	Longitude float64     `json:"longitude" orm:"longitude"  ` //
	City      string      `json:"city"      orm:"city"       ` //
	Address   string      `json:"address"   orm:"address"    ` //
	IsCurrent bool        `json:"isCurrent" orm:"is_current" ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
