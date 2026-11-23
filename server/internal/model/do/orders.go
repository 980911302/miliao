// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Orders is the golang structure of table orders for DAO operations like Where/Data.
type Orders struct {
	g.Meta            `orm:"table:orders, do:true"`
	Id                any         //
	OrderNo           any         //
	UserId            any         //
	ProductId         any         //
	Channel           any         //
	Status            any         //
	PriceFen          any         //
	Tier              any         //
	Months            any         //
	IsPermanent       any         //
	ProductSnapshot   any         //
	TransactionNo     any         //
	PurchaseTokenHash any         //
	PaidAt            *gtime.Time //
	CreatedAt         *gtime.Time //
	UpdatedAt         *gtime.Time //
}
