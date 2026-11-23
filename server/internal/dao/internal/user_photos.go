// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserPhotosDao is the data access object for the table user_photos.
type UserPhotosDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserPhotosColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserPhotosColumns defines and stores column names for the table user_photos.
type UserPhotosColumns struct {
	Id            string //
	UserId        string //
	ObjectKey     string //
	IsFaceMatched string //
	FaceScore     string //
	DeletedAt     string //
	CreatedAt     string //
	UpdatedAt     string //
}

// userPhotosColumns holds the columns for the table user_photos.
var userPhotosColumns = UserPhotosColumns{
	Id:            "id",
	UserId:        "user_id",
	ObjectKey:     "object_key",
	IsFaceMatched: "is_face_matched",
	FaceScore:     "face_score",
	DeletedAt:     "deleted_at",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewUserPhotosDao creates and returns a new DAO object for table data access.
func NewUserPhotosDao(handlers ...gdb.ModelHandler) *UserPhotosDao {
	return &UserPhotosDao{
		group:    "default",
		table:    "user_photos",
		columns:  userPhotosColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserPhotosDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserPhotosDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserPhotosDao) Columns() UserPhotosColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserPhotosDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserPhotosDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserPhotosDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
