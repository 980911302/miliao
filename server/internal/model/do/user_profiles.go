// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserProfiles is the golang structure of table user_profiles for DAO operations like Where/Data.
type UserProfiles struct {
	g.Meta               `orm:"table:user_profiles, do:true"`
	UserId               any         //
	Avatar               any         //
	Nickname             any         //
	Sex                  any         //
	Birthday             *gtime.Time //
	Province             any         //
	City                 any         //
	HeightCm             any         //
	Occupation           any         //
	Relationship         any         //
	Signature            any         //
	PortraitTags         any         //
	OnboardingStep       any         //
	Wechat               any         //
	IsRealPersonVerified any         //
	IsAlbumVerified      any         //
	IsVideoVerified      any         //
	HideDistance         any         //
	HideLocations        any         //
	InvisibleVisit       any         //
	CreatedAt            *gtime.Time //
	UpdatedAt            *gtime.Time //
}
