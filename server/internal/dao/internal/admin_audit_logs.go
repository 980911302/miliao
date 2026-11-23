// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AdminAuditLogsDao is the data access object for the table admin_audit_logs.
type AdminAuditLogsDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  AdminAuditLogsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// AdminAuditLogsColumns defines and stores column names for the table admin_audit_logs.
type AdminAuditLogsColumns struct {
	Id        string //
	AdminId   string //
	Action    string //
	Resource  string //
	Detail    string //
	CreatedAt string //
	UpdatedAt string //
}

// adminAuditLogsColumns holds the columns for the table admin_audit_logs.
var adminAuditLogsColumns = AdminAuditLogsColumns{
	Id:        "id",
	AdminId:   "admin_id",
	Action:    "action",
	Resource:  "resource",
	Detail:    "detail",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewAdminAuditLogsDao creates and returns a new DAO object for table data access.
func NewAdminAuditLogsDao(handlers ...gdb.ModelHandler) *AdminAuditLogsDao {
	return &AdminAuditLogsDao{
		group:    "default",
		table:    "admin_audit_logs",
		columns:  adminAuditLogsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AdminAuditLogsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AdminAuditLogsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AdminAuditLogsDao) Columns() AdminAuditLogsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AdminAuditLogsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AdminAuditLogsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AdminAuditLogsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
