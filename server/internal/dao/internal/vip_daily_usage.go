// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// VipDailyUsageDao is the data access object for the table vip_daily_usage.
type VipDailyUsageDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  VipDailyUsageColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// VipDailyUsageColumns defines and stores column names for the table vip_daily_usage.
type VipDailyUsageColumns struct {
	Id             string //
	UserId         string //
	UsageDate      string //
	WechatUsed     string //
	ChatUsed       string //
	VideoUsed      string //
	FemaleChatUsed string //
	CreatedAt      string //
	UpdatedAt      string //
	WechatGranted  string //
	ChatGranted    string //
	VideoGranted   string //
}

// vipDailyUsageColumns holds the columns for the table vip_daily_usage.
var vipDailyUsageColumns = VipDailyUsageColumns{
	Id:             "id",
	UserId:         "user_id",
	UsageDate:      "usage_date",
	WechatUsed:     "wechat_used",
	ChatUsed:       "chat_used",
	VideoUsed:      "video_used",
	FemaleChatUsed: "female_chat_used",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
	WechatGranted:  "wechat_granted",
	ChatGranted:    "chat_granted",
	VideoGranted:   "video_granted",
}

// NewVipDailyUsageDao creates and returns a new DAO object for table data access.
func NewVipDailyUsageDao(handlers ...gdb.ModelHandler) *VipDailyUsageDao {
	return &VipDailyUsageDao{
		group:    "default",
		table:    "vip_daily_usage",
		columns:  vipDailyUsageColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *VipDailyUsageDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *VipDailyUsageDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *VipDailyUsageDao) Columns() VipDailyUsageColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *VipDailyUsageDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *VipDailyUsageDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *VipDailyUsageDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
