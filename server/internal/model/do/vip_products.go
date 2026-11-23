// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// VipProducts is the golang structure of table vip_products for DAO operations like Where/Data.
type VipProducts struct {
	g.Meta          `orm:"table:vip_products, do:true"`
	Id              any         //
	Tier            any         //
	Name            any         //
	PriceFen        any         //
	Months          any         //
	IsPermanent     any         //
	PayQuantity     any         //
	HuaweiProductId any         //
	Enabled         any         //
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
}
