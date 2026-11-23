// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// WechatUnlocks is the golang structure of table wechat_unlocks for DAO operations like Where/Data.
type WechatUnlocks struct {
	g.Meta       `orm:"table:wechat_unlocks, do:true"`
	Id           any         //
	UserId       any         //
	TargetUserId any         //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
