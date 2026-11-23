// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserLocationsDao is the data access object for the table user_locations.
type UserLocationsDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  UserLocationsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// UserLocationsColumns defines and stores column names for the table user_locations.
type UserLocationsColumns struct {
	Id        string //
	UserId    string //
	Latitude  string //
	Longitude string //
	City      string //
	Address   string //
	IsCurrent string //
	CreatedAt string //
	UpdatedAt string //
}

// userLocationsColumns holds the columns for the table user_locations.
var userLocationsColumns = UserLocationsColumns{
	Id:        "id",
	UserId:    "user_id",
	Latitude:  "latitude",
	Longitude: "longitude",
	City:      "city",
	Address:   "address",
	IsCurrent: "is_current",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewUserLocationsDao creates and returns a new DAO object for table data access.
func NewUserLocationsDao(handlers ...gdb.ModelHandler) *UserLocationsDao {
	return &UserLocationsDao{
		group:    "default",
		table:    "user_locations",
		columns:  userLocationsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserLocationsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserLocationsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserLocationsDao) Columns() UserLocationsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserLocationsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserLocationsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserLocationsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
