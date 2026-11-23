// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserVideosDao is the data access object for the table user_videos.
type UserVideosDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserVideosColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserVideosColumns defines and stores column names for the table user_videos.
type UserVideosColumns struct {
	Id           string //
	UserId       string //
	ObjectKey    string //
	CoverKey     string //
	SizeBytes    string //
	Status       string //
	ReviewReason string //
	ReviewedBy   string //
	DeletedAt    string //
	CreatedAt    string //
	UpdatedAt    string //
}

// userVideosColumns holds the columns for the table user_videos.
var userVideosColumns = UserVideosColumns{
	Id:           "id",
	UserId:       "user_id",
	ObjectKey:    "object_key",
	CoverKey:     "cover_key",
	SizeBytes:    "size_bytes",
	Status:       "status",
	ReviewReason: "review_reason",
	ReviewedBy:   "reviewed_by",
	DeletedAt:    "deleted_at",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewUserVideosDao creates and returns a new DAO object for table data access.
func NewUserVideosDao(handlers ...gdb.ModelHandler) *UserVideosDao {
	return &UserVideosDao{
		group:    "default",
		table:    "user_videos",
		columns:  userVideosColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserVideosDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserVideosDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserVideosDao) Columns() UserVideosColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserVideosDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserVideosDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserVideosDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
