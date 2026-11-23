// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Orders is the golang structure for table orders.
type Orders struct {
	Id                int64       `json:"id"                orm:"id"                  ` //
	OrderNo           string      `json:"orderNo"           orm:"order_no"            ` //
	UserId            int64       `json:"userId"            orm:"user_id"             ` //
	ProductId         int64       `json:"productId"         orm:"product_id"          ` //
	Channel           string      `json:"channel"           orm:"channel"             ` //
	Status            string      `json:"status"            orm:"status"              ` //
	PriceFen          int64       `json:"priceFen"          orm:"price_fen"           ` //
	Tier              string      `json:"tier"              orm:"tier"                ` //
	Months            int         `json:"months"            orm:"months"              ` //
	IsPermanent       bool        `json:"isPermanent"       orm:"is_permanent"        ` //
	ProductSnapshot   string      `json:"productSnapshot"   orm:"product_snapshot"    ` //
	TransactionNo     string      `json:"transactionNo"     orm:"transaction_no"      ` //
	PurchaseTokenHash string      `json:"purchaseTokenHash" orm:"purchase_token_hash" ` //
	PaidAt            *gtime.Time `json:"paidAt"            orm:"paid_at"             ` //
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          ` //
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"          ` //
}
