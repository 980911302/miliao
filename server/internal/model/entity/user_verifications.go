// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserVerifications is the golang structure for table user_verifications.
type UserVerifications struct {
	Id                int64       `json:"id"                orm:"id"                 ` //
	UserId            int64       `json:"userId"            orm:"user_id"            ` //
	Kind              string      `json:"kind"              orm:"kind"               ` //
	Status            string      `json:"status"            orm:"status"             ` //
	ProviderReference string      `json:"providerReference" orm:"provider_reference" ` //
	EvidenceKey       string      `json:"evidenceKey"       orm:"evidence_key"       ` //
	Score             float64     `json:"score"             orm:"score"              ` //
	Reason            string      `json:"reason"            orm:"reason"             ` //
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"         ` //
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"         ` //
}
