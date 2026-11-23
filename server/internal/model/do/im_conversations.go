// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ImConversations is the golang structure of table im_conversations for DAO operations like Where/Data.
type ImConversations struct {
	g.Meta            `orm:"table:im_conversations, do:true"`
	Id                any         //
	UserId            any         //
	PeerUserId        any         //
	LastMessageId     any         //
	LastReadMessageId any         //
	UnreadCount       any         //
	DeletedAt         *gtime.Time //
	CreatedAt         *gtime.Time //
	UpdatedAt         *gtime.Time //
}
