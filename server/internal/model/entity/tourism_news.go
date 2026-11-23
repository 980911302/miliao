// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TourismNews is the golang structure for table tourism_news.
type TourismNews struct {
	Id        int64       `json:"id"        orm:"id"         ` //
	Title     string      `json:"title"     orm:"title"      ` //
	CoverKey  string      `json:"coverKey"  orm:"cover_key"  ` //
	Content   string      `json:"content"   orm:"content"    ` //
	Published bool        `json:"published" orm:"published"  ` //
	AuthorId  int64       `json:"authorId"  orm:"author_id"  ` //
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
