// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ImConversations is the golang structure for table im_conversations.
type ImConversations struct {
	Id                int64       `json:"id"                orm:"id"                   ` //
	UserId            int64       `json:"userId"            orm:"user_id"              ` //
	PeerUserId        int64       `json:"peerUserId"        orm:"peer_user_id"         ` //
	LastMessageId     int64       `json:"lastMessageId"     orm:"last_message_id"      ` //
	LastReadMessageId int64       `json:"lastReadMessageId" orm:"last_read_message_id" ` //
	UnreadCount       int         `json:"unreadCount"       orm:"unread_count"         ` //
	DeletedAt         *gtime.Time `json:"deletedAt"         orm:"deleted_at"           ` //
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"           ` //
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"           ` //
}
