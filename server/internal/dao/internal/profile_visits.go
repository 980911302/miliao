// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProfileVisitsDao is the data access object for the table profile_visits.
type ProfileVisitsDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  ProfileVisitsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// ProfileVisitsColumns defines and stores column names for the table profile_visits.
type ProfileVisitsColumns struct {
	Id            string //
	UserId        string //
	VisitorUserId string //
	VisitCount    string //
	LastVisitedAt string //
	CreatedAt     string //
	UpdatedAt     string //
}

// profileVisitsColumns holds the columns for the table profile_visits.
var profileVisitsColumns = ProfileVisitsColumns{
	Id:            "id",
	UserId:        "user_id",
	VisitorUserId: "visitor_user_id",
	VisitCount:    "visit_count",
	LastVisitedAt: "last_visited_at",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewProfileVisitsDao creates and returns a new DAO object for table data access.
func NewProfileVisitsDao(handlers ...gdb.ModelHandler) *ProfileVisitsDao {
	return &ProfileVisitsDao{
		group:    "default",
		table:    "profile_visits",
		columns:  profileVisitsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProfileVisitsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProfileVisitsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProfileVisitsDao) Columns() ProfileVisitsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProfileVisitsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProfileVisitsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ProfileVisitsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
