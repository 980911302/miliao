// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Reports is the golang structure for table reports.
type Reports struct {
	Id           int64       `json:"id"           orm:"id"             ` //
	UserId       int64       `json:"userId"       orm:"user_id"        ` //
	TargetUserId int64       `json:"targetUserId" orm:"target_user_id" ` //
	ResourceType string      `json:"resourceType" orm:"resource_type"  ` //
	ResourceId   int64       `json:"resourceId"   orm:"resource_id"    ` //
	Content      string      `json:"content"      orm:"content"        ` //
	EvidenceKeys string      `json:"evidenceKeys" orm:"evidence_keys"  ` //
	Status       string      `json:"status"       orm:"status"         ` //
	Resolution   string      `json:"resolution"   orm:"resolution"     ` //
	HandledBy    int64       `json:"handledBy"    orm:"handled_by"     ` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"     ` //
}
