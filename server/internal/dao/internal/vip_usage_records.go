// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// VipUsageRecordsDao is the data access object for the table vip_usage_records.
type VipUsageRecordsDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  VipUsageRecordsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// VipUsageRecordsColumns defines and stores column names for the table vip_usage_records.
type VipUsageRecordsColumns struct {
	Id           string //
	UserId       string //
	TargetUserId string //
	Action       string //
	ResourceId   string //
	UsageDate    string //
	Refunded     string //
	CreatedAt    string //
	UpdatedAt    string //
}

// vipUsageRecordsColumns holds the columns for the table vip_usage_records.
var vipUsageRecordsColumns = VipUsageRecordsColumns{
	Id:           "id",
	UserId:       "user_id",
	TargetUserId: "target_user_id",
	Action:       "action",
	ResourceId:   "resource_id",
	UsageDate:    "usage_date",
	Refunded:     "refunded",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewVipUsageRecordsDao creates and returns a new DAO object for table data access.
func NewVipUsageRecordsDao(handlers ...gdb.ModelHandler) *VipUsageRecordsDao {
	return &VipUsageRecordsDao{
		group:    "default",
		table:    "vip_usage_records",
		columns:  vipUsageRecordsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *VipUsageRecordsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *VipUsageRecordsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *VipUsageRecordsDao) Columns() VipUsageRecordsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *VipUsageRecordsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *VipUsageRecordsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *VipUsageRecordsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
