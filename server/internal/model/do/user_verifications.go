// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserVerifications is the golang structure of table user_verifications for DAO operations like Where/Data.
type UserVerifications struct {
	g.Meta            `orm:"table:user_verifications, do:true"`
	Id                any         //
	UserId            any         //
	Kind              any         //
	Status            any         //
	ProviderReference any         //
	EvidenceKey       any         //
	Score             any         //
	Reason            any         //
	CreatedAt         *gtime.Time //
	UpdatedAt         *gtime.Time //
}
