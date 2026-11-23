// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SystemNotificationsDao is the data access object for the table system_notifications.
type SystemNotificationsDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  SystemNotificationsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// SystemNotificationsColumns defines and stores column names for the table system_notifications.
type SystemNotificationsColumns struct {
	Id        string //
	UserId    string //
	Title     string //
	Content   string //
	IsRead    string //
	CreatedAt string //
	UpdatedAt string //
}

// systemNotificationsColumns holds the columns for the table system_notifications.
var systemNotificationsColumns = SystemNotificationsColumns{
	Id:        "id",
	UserId:    "user_id",
	Title:     "title",
	Content:   "content",
	IsRead:    "is_read",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewSystemNotificationsDao creates and returns a new DAO object for table data access.
func NewSystemNotificationsDao(handlers ...gdb.ModelHandler) *SystemNotificationsDao {
	return &SystemNotificationsDao{
		group:    "default",
		table:    "system_notifications",
		columns:  systemNotificationsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SystemNotificationsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SystemNotificationsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SystemNotificationsDao) Columns() SystemNotificationsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SystemNotificationsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SystemNotificationsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SystemNotificationsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
