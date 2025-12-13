// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StorhouseDao is the data access object for table StorHouse.
type StorhouseDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns StorhouseColumns // columns contains all the column names of Table for convenient usage.
}

// StorhouseColumns defines and stores column names for table StorHouse.
type StorhouseColumns struct {
	SId          string //
	SFullid      string //
	SParentid    string //
	SLayer       string //
	SSoncount    string //
	SSonall      string //
	SSyb         string //
	UCode        string //
	UName        string //
	UAlias       string //
	UFastcode    string //
	URemark      string //
	Storclass    string //
	BackupId     string //
	Editdatetime string //
	SCheckedit   string //
}

// storhouseColumns holds the columns for table StorHouse.
var storhouseColumns = StorhouseColumns{
	SId:          "s_ID",
	SFullid:      "s_FullID",
	SParentid:    "s_ParentID",
	SLayer:       "s_Layer",
	SSoncount:    "s_SonCount",
	SSonall:      "s_SonAll",
	SSyb:         "s_Syb",
	UCode:        "u_Code",
	UName:        "u_Name",
	UAlias:       "u_Alias",
	UFastcode:    "u_FastCode",
	URemark:      "u_Remark",
	Storclass:    "StorClass",
	BackupId:     "Backup_ID",
	Editdatetime: "EditDateTime",
	SCheckedit:   "s_checkEdit",
}

// NewStorhouseDao creates and returns a new DAO object for table data access.
func NewStorhouseDao() *StorhouseDao {
	return &StorhouseDao{
		group:   "default",
		table:   "StorHouse",
		columns: storhouseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StorhouseDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *StorhouseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StorhouseDao) Columns() StorhouseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StorhouseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StorhouseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StorhouseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
