// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// VipProductsDao is the data access object for the table vip_products.
type VipProductsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  VipProductsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// VipProductsColumns defines and stores column names for the table vip_products.
type VipProductsColumns struct {
	Id              string //
	Tier            string //
	Name            string //
	PriceFen        string //
	Months          string //
	IsPermanent     string //
	PayQuantity     string //
	HuaweiProductId string //
	Enabled         string //
	CreatedAt       string //
	UpdatedAt       string //
}

// vipProductsColumns holds the columns for the table vip_products.
var vipProductsColumns = VipProductsColumns{
	Id:              "id",
	Tier:            "tier",
	Name:            "name",
	PriceFen:        "price_fen",
	Months:          "months",
	IsPermanent:     "is_permanent",
	PayQuantity:     "pay_quantity",
	HuaweiProductId: "huawei_product_id",
	Enabled:         "enabled",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewVipProductsDao creates and returns a new DAO object for table data access.
func NewVipProductsDao(handlers ...gdb.ModelHandler) *VipProductsDao {
	return &VipProductsDao{
		group:    "default",
		table:    "vip_products",
		columns:  vipProductsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *VipProductsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *VipProductsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *VipProductsDao) Columns() VipProductsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *VipProductsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *VipProductsDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *VipProductsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
