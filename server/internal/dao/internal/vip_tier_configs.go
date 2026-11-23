// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// VipTierConfigsDao is the data access object for the table vip_tier_configs.
type VipTierConfigsDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  VipTierConfigsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// VipTierConfigsColumns defines and stores column names for the table vip_tier_configs.
type VipTierConfigsColumns struct {
	Tier        string //
	WechatQuota string //
	ChatQuota   string //
	VideoQuota  string //
	CreatedAt   string //
	UpdatedAt   string //
}

// vipTierConfigsColumns holds the columns for the table vip_tier_configs.
var vipTierConfigsColumns = VipTierConfigsColumns{
	Tier:        "tier",
	WechatQuota: "wechat_quota",
	ChatQuota:   "chat_quota",
	VideoQuota:  "video_quota",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewVipTierConfigsDao creates and returns a new DAO object for table data access.
func NewVipTierConfigsDao(handlers ...gdb.ModelHandler) *VipTierConfigsDao {
	return &VipTierConfigsDao{
		group:    "default",
		table:    "vip_tier_configs",
		columns:  vipTierConfigsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *VipTierConfigsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *VipTierConfigsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *VipTierConfigsDao) Columns() VipTierConfigsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *VipTierConfigsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *VipTierConfigsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *VipTierConfigsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
