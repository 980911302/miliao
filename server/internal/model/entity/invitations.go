// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Invitations is the golang structure for table invitations.
type Invitations struct {
	Id              int64       `json:"id"              orm:"id"               ` //
	UserId          int64       `json:"userId"          orm:"user_id"          ` //
	Scene           string      `json:"scene"           orm:"scene"            ` //
	OriginCity      string      `json:"originCity"      orm:"origin_city"      ` //
	DestinationCity string      `json:"destinationCity" orm:"destination_city" ` //
	StartsOn        *gtime.Time `json:"startsOn"        orm:"starts_on"        ` //
	EndsOn          *gtime.Time `json:"endsOn"          orm:"ends_on"          ` //
	Plan            string      `json:"plan"            orm:"plan"             ` //
	PoiName         string      `json:"poiName"         orm:"poi_name"         ` //
	Latitude        float64     `json:"latitude"        orm:"latitude"         ` //
	Longitude       float64     `json:"longitude"       orm:"longitude"        ` //
	DeletedAt       *gtime.Time `json:"deletedAt"       orm:"deleted_at"       ` //
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"       ` //
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"       ` //
}
