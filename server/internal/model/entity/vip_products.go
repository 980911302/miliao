// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// VipProducts is the golang structure for table vip_products.
type VipProducts struct {
	Id              int64       `json:"id"              orm:"id"                ` //
	Tier            string      `json:"tier"            orm:"tier"              ` //
	Name            string      `json:"name"            orm:"name"              ` //
	PriceFen        int64       `json:"priceFen"        orm:"price_fen"         ` //
	Months          int         `json:"months"          orm:"months"            ` //
	IsPermanent     bool        `json:"isPermanent"     orm:"is_permanent"      ` //
	PayQuantity     int64       `json:"payQuantity"     orm:"pay_quantity"      ` //
	HuaweiProductId string      `json:"huaweiProductId" orm:"huawei_product_id" ` //
	Enabled         bool        `json:"enabled"         orm:"enabled"           ` //
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"        ` //
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"        ` //
}
