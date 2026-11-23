// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// FollowsDao is the data access object for the table follows.
type FollowsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  FollowsColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// FollowsColumns defines and stores column names for the table follows.
type FollowsColumns struct {
	Id           string //
	UserId       string //
	TargetUserId string //
	CreatedAt    string //
	UpdatedAt    string //
}

// followsColumns holds the columns for the table follows.
var followsColumns = FollowsColumns{
	Id:           "id",
	UserId:       "user_id",
	TargetUserId: "target_user_id",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewFollowsDao creates and returns a new DAO object for table data access.
func NewFollowsDao(handlers ...gdb.ModelHandler) *FollowsDao {
	return &FollowsDao{
		group:    "default",
		table:    "follows",
		columns:  followsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *FollowsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *FollowsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *FollowsDao) Columns() FollowsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *FollowsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *FollowsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *FollowsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
