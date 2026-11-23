// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProfileVisits is the golang structure for table profile_visits.
type ProfileVisits struct {
	Id            int64       `json:"id"            orm:"id"              ` //
	UserId        int64       `json:"userId"        orm:"user_id"         ` //
	VisitorUserId int64       `json:"visitorUserId" orm:"visitor_user_id" ` //
	VisitCount    int64       `json:"visitCount"    orm:"visit_count"     ` //
	LastVisitedAt *gtime.Time `json:"lastVisitedAt" orm:"last_visited_at" ` //
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"      ` //
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"      ` //
}
