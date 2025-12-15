// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BilltypeDao is the data access object for table BillType.
type BilltypeDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns BilltypeColumns // columns contains all the column names of Table for convenient usage.
}

// BilltypeColumns defines and stores column names for table BillType.
type BilltypeColumns struct {
	SDispindex    string //
	SId           string //
	SFullid       string //
	SParent       string //
	SSoncount     string //
	Billname      string //
	Billtype      string //
	Tabletype     string //
	Inouttype     string //
	Sign1         string //
	Sign2         string //
	Sign3         string //
	Sign4         string //
	Sign5         string //
	Sign6         string //
	Sign7         string //
	Sign8         string //
	Sign9         string //
	Sign10        string //
	Vouchertypeid string //
	Rver          string //
}

// billtypeColumns holds the columns for table BillType.
var billtypeColumns = BilltypeColumns{
	SDispindex:    "s_DispIndex",
	SId:           "s_ID",
	SFullid:       "s_FullID",
	SParent:       "s_Parent",
	SSoncount:     "s_SonCount",
	Billname:      "BillName",
	Billtype:      "BillType",
	Tabletype:     "TableType",
	Inouttype:     "InOutType",
	Sign1:         "Sign1",
	Sign2:         "Sign2",
	Sign3:         "Sign3",
	Sign4:         "Sign4",
	Sign5:         "Sign5",
	Sign6:         "Sign6",
	Sign7:         "Sign7",
	Sign8:         "Sign8",
	Sign9:         "Sign9",
	Sign10:        "Sign10",
	Vouchertypeid: "VoucherTypeID",
	Rver:          "rVer",
}

// NewBilltypeDao creates and returns a new DAO object for table data access.
func NewBilltypeDao() *BilltypeDao {
	return &BilltypeDao{
		group:   "default",
		table:   "BillType",
		columns: billtypeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BilltypeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *BilltypeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *BilltypeDao) Columns() BilltypeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *BilltypeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BilltypeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *BilltypeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
