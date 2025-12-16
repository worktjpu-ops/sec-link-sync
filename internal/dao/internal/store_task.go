// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreTaskDao is the data access object for table df_store_task.
type StoreTaskDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns StoreTaskColumns // columns contains all the column names of Table for convenient usage.
}

// StoreTaskColumns defines and stores column names for table df_store_task.
type StoreTaskColumns struct {
	Id         string //
	TaskId     string //
	StoreId    string //
	CliId      string //
	TaskAction string //
	TaskData   string //
	Req        string //
	ReqAt      string //
	Resp       string //
	RespAt     string //
	Status     string //
	CreatedAt  string //
	UpdatedAt  string //
}

// storeTaskColumns holds the columns for table df_store_task.
var storeTaskColumns = StoreTaskColumns{
	Id:         "id",
	TaskId:     "task_id",
	StoreId:    "store_id",
	CliId:      "cli_id",
	TaskAction: "task_action",
	TaskData:   "task_data",
	Req:        "req",
	ReqAt:      "req_at",
	Resp:       "resp",
	RespAt:     "resp_at",
	Status:     "status",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
}

// NewStoreTaskDao creates and returns a new DAO object for table data access.
func NewStoreTaskDao() *StoreTaskDao {
	return &StoreTaskDao{
		group:   "default",
		table:   "df_store_task",
		columns: storeTaskColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreTaskDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *StoreTaskDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreTaskDao) Columns() StoreTaskColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreTaskDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreTaskDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
