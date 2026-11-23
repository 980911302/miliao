// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserProfiles is the golang structure for table user_profiles.
type UserProfiles struct {
	UserId               int64       `json:"userId"               orm:"user_id"                 ` //
	Avatar               string      `json:"avatar"               orm:"avatar"                  ` //
	Nickname             string      `json:"nickname"             orm:"nickname"                ` //
	Sex                  string      `json:"sex"                  orm:"sex"                     ` //
	Birthday             *gtime.Time `json:"birthday"             orm:"birthday"                ` //
	Province             string      `json:"province"             orm:"province"                ` //
	City                 string      `json:"city"                 orm:"city"                    ` //
	HeightCm             int         `json:"heightCm"             orm:"height_cm"               ` //
	Occupation           string      `json:"occupation"           orm:"occupation"              ` //
	Relationship         string      `json:"relationship"         orm:"relationship"            ` //
	Signature            string      `json:"signature"            orm:"signature"               ` //
	PortraitTags         string      `json:"portraitTags"         orm:"portrait_tags"           ` //
	OnboardingStep       int         `json:"onboardingStep"       orm:"onboarding_step"         ` //
	Wechat               string      `json:"wechat"               orm:"wechat"                  ` //
	IsRealPersonVerified bool        `json:"isRealPersonVerified" orm:"is_real_person_verified" ` //
	IsAlbumVerified      bool        `json:"isAlbumVerified"      orm:"is_album_verified"       ` //
	IsVideoVerified      bool        `json:"isVideoVerified"      orm:"is_video_verified"       ` //
	HideDistance         bool        `json:"hideDistance"         orm:"hide_distance"           ` //
	HideLocations        bool        `json:"hideLocations"        orm:"hide_locations"          ` //
	InvisibleVisit       bool        `json:"invisibleVisit"       orm:"invisible_visit"         ` //
	CreatedAt            *gtime.Time `json:"createdAt"            orm:"created_at"              ` //
	UpdatedAt            *gtime.Time `json:"updatedAt"            orm:"updated_at"              ` //
}
