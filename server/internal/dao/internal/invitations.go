// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// InvitationsDao is the data access object for the table invitations.
type InvitationsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  InvitationsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// InvitationsColumns defines and stores column names for the table invitations.
type InvitationsColumns struct {
	Id              string //
	UserId          string //
	Scene           string //
	OriginCity      string //
	DestinationCity string //
	StartsOn        string //
	EndsOn          string //
	Plan            string //
	PoiName         string //
	Latitude        string //
	Longitude       string //
	DeletedAt       string //
	CreatedAt       string //
	UpdatedAt       string //
}

// invitationsColumns holds the columns for the table invitations.
var invitationsColumns = InvitationsColumns{
	Id:              "id",
	UserId:          "user_id",
	Scene:           "scene",
	OriginCity:      "origin_city",
	DestinationCity: "destination_city",
	StartsOn:        "starts_on",
	EndsOn:          "ends_on",
	Plan:            "plan",
	PoiName:         "poi_name",
	Latitude:        "latitude",
	Longitude:       "longitude",
	DeletedAt:       "deleted_at",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewInvitationsDao creates and returns a new DAO object for table data access.
func NewInvitationsDao(handlers ...gdb.ModelHandler) *InvitationsDao {
	return &InvitationsDao{
		group:    "default",
		table:    "invitations",
		columns:  invitationsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *InvitationsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *InvitationsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *InvitationsDao) Columns() InvitationsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *InvitationsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *InvitationsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *InvitationsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
