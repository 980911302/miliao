// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ImMessages is the golang structure of table im_messages for DAO operations like Where/Data.
type ImMessages struct {
	g.Meta      `orm:"table:im_messages, do:true"`
	Id          any         //
	ConvId      any         //
	FromUserId  any         //
	ToUserId    any         //
	ClientMsgId any         //
	MsgType     any         //
	Content     any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
