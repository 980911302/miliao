// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SystemNotifications is the golang structure for table system_notifications.
type SystemNotifications struct {
	Id        int64       `json:"id"        orm:"id"         ` //
	UserId    int64       `json:"userId"    orm:"user_id"    ` //
	Title     string      `json:"title"     orm:"title"      ` //
	Content   string      `json:"content"   orm:"content"    ` //
	IsRead    bool        `json:"isRead"    orm:"is_read"    ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
