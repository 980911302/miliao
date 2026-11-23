// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserMembershipsDao is the data access object for the table user_memberships.
type UserMembershipsDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  UserMembershipsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// UserMembershipsColumns defines and stores column names for the table user_memberships.
type UserMembershipsColumns struct {
	Id          string //
	UserId      string //
	Tier        string //
	ExpiresAt   string //
	IsPermanent string //
	CreatedAt   string //
	UpdatedAt   string //
}

// userMembershipsColumns holds the columns for the table user_memberships.
var userMembershipsColumns = UserMembershipsColumns{
	Id:          "id",
	UserId:      "user_id",
	Tier:        "tier",
	ExpiresAt:   "expires_at",
	IsPermanent: "is_permanent",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewUserMembershipsDao creates and returns a new DAO object for table data access.
func NewUserMembershipsDao(handlers ...gdb.ModelHandler) *UserMembershipsDao {
	return &UserMembershipsDao{
		group:    "default",
		table:    "user_memberships",
		columns:  userMembershipsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserMembershipsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserMembershipsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserMembershipsDao) Columns() UserMembershipsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserMembershipsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserMembershipsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserMembershipsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
