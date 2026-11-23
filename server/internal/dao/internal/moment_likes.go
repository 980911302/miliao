// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// MomentLikesDao is the data access object for the table moment_likes.
type MomentLikesDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  MomentLikesColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// MomentLikesColumns defines and stores column names for the table moment_likes.
type MomentLikesColumns struct {
	Id        string //
	MomentId  string //
	UserId    string //
	IsRead    string //
	CreatedAt string //
	UpdatedAt string //
}

// momentLikesColumns holds the columns for the table moment_likes.
var momentLikesColumns = MomentLikesColumns{
	Id:        "id",
	MomentId:  "moment_id",
	UserId:    "user_id",
	IsRead:    "is_read",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewMomentLikesDao creates and returns a new DAO object for table data access.
func NewMomentLikesDao(handlers ...gdb.ModelHandler) *MomentLikesDao {
	return &MomentLikesDao{
		group:    "default",
		table:    "moment_likes",
		columns:  momentLikesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *MomentLikesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *MomentLikesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *MomentLikesDao) Columns() MomentLikesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *MomentLikesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *MomentLikesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *MomentLikesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
