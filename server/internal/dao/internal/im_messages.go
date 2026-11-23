// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ImMessagesDao is the data access object for the table im_messages.
type ImMessagesDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ImMessagesColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ImMessagesColumns defines and stores column names for the table im_messages.
type ImMessagesColumns struct {
	Id          string //
	ConvId      string //
	FromUserId  string //
	ToUserId    string //
	ClientMsgId string //
	MsgType     string //
	Content     string //
	CreatedAt   string //
	UpdatedAt   string //
}

// imMessagesColumns holds the columns for the table im_messages.
var imMessagesColumns = ImMessagesColumns{
	Id:          "id",
	ConvId:      "conv_id",
	FromUserId:  "from_user_id",
	ToUserId:    "to_user_id",
	ClientMsgId: "client_msg_id",
	MsgType:     "msg_type",
	Content:     "content",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewImMessagesDao creates and returns a new DAO object for table data access.
func NewImMessagesDao(handlers ...gdb.ModelHandler) *ImMessagesDao {
	return &ImMessagesDao{
		group:    "default",
		table:    "im_messages",
		columns:  imMessagesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ImMessagesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ImMessagesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ImMessagesDao) Columns() ImMessagesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ImMessagesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ImMessagesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ImMessagesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
