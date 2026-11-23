// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ImMessages is the golang structure for table im_messages.
type ImMessages struct {
	Id          int64       `json:"id"          orm:"id"            ` //
	ConvId      string      `json:"convId"      orm:"conv_id"       ` //
	FromUserId  int64       `json:"fromUserId"  orm:"from_user_id"  ` //
	ToUserId    int64       `json:"toUserId"    orm:"to_user_id"    ` //
	ClientMsgId string      `json:"clientMsgId" orm:"client_msg_id" ` //
	MsgType     string      `json:"msgType"     orm:"msg_type"      ` //
	Content     string      `json:"content"     orm:"content"       ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"    ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"    ` //
}
