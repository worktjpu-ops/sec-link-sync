// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CommoninfoDao is the data access object for table CommonInfo.
type CommoninfoDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns CommoninfoColumns // columns contains all the column names of Table for convenient usage.
}

// CommoninfoColumns defines and stores column names for table CommonInfo.
type CommoninfoColumns struct {
	SId          string //
	SSyb         string //
	SClass       string //
	UCode        string //
	UName        string //
	UAlias       string //
	UFastcode    string //
	URemark      string //
	UDispindex   string //
	FxtIsadd     string //
	FxtCode      string //
	Editdatetime string //
	SCheckedit   string //
}

// commoninfoColumns holds the columns for table CommonInfo.
var commoninfoColumns = CommoninfoColumns{
	SId:          "s_ID",
	SSyb:         "s_Syb",
	SClass:       "s_Class",
	UCode:        "u_Code",
	UName:        "u_Name",
	UAlias:       "u_Alias",
	UFastcode:    "u_FastCode",
	URemark:      "u_Remark",
	UDispindex:   "u_DispIndex",
	FxtIsadd:     "Fxt_isAdd",
	FxtCode:      "Fxt_code",
	Editdatetime: "EditDateTime",
	SCheckedit:   "s_checkEdit",
}

// NewCommoninfoDao creates and returns a new DAO object for table data access.
func NewCommoninfoDao() *CommoninfoDao {
	return &CommoninfoDao{
		group:   "default",
		table:   "CommonInfo",
		columns: commoninfoColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *CommoninfoDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *CommoninfoDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *CommoninfoDao) Columns() CommoninfoColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *CommoninfoDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *CommoninfoDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *CommoninfoDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
