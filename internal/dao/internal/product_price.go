// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductpriceDao is the data access object for table ProductPrice.
type ProductpriceDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns ProductpriceColumns // columns contains all the column names of Table for convenient usage.
}

// ProductpriceColumns defines and stores column names for table ProductPrice.
type ProductpriceColumns struct {
	ProdpriceId        string //
	ProdId             string //
	ProdDw             string //
	Acourseofeexchange string //
	Preprice1          string //
	Preprice2          string //
	Preprice3          string //
	Preprice4          string //
	Preprice5          string //
	Preprice6          string //
	Rectinprice        string //
	Rectoutprice       string //
	Deducttype         string //
	Deduct             string //
	Serialnum          string //
	Lowprice           string //
	Defautin           string //
	Defautout          string //
	Barcode            string //
	Vipprice           string //
	Editdatetime       string //
	Preprice7          string //
	Preprice8          string //
	Preprice9          string //
	Preprice10         string //
	Preprice11         string //
	SCheckedit         string //
}

// productpriceColumns holds the columns for table ProductPrice.
var productpriceColumns = ProductpriceColumns{
	ProdpriceId:        "ProdPrice_ID",
	ProdId:             "Prod_ID",
	ProdDw:             "Prod_DW",
	Acourseofeexchange: "ACourseOfEexchange",
	Preprice1:          "PrePrice1",
	Preprice2:          "PrePrice2",
	Preprice3:          "PrePrice3",
	Preprice4:          "PrePrice4",
	Preprice5:          "PrePrice5",
	Preprice6:          "PrePrice6",
	Rectinprice:        "RectInPrice",
	Rectoutprice:       "RectOutPrice",
	Deducttype:         "DeductType",
	Deduct:             "Deduct",
	Serialnum:          "SerialNum",
	Lowprice:           "LowPrice",
	Defautin:           "DefautIN",
	Defautout:          "DefautOut",
	Barcode:            "BarCode",
	Vipprice:           "VipPrice",
	Editdatetime:       "EditDateTime",
	Preprice7:          "PrePrice7",
	Preprice8:          "PrePrice8",
	Preprice9:          "PrePrice9",
	Preprice10:         "PrePrice10",
	Preprice11:         "PrePrice11",
	SCheckedit:         "s_checkEdit",
}

// NewProductpriceDao creates and returns a new DAO object for table data access.
func NewProductpriceDao() *ProductpriceDao {
	return &ProductpriceDao{
		group:   "default",
		table:   "ProductPrice",
		columns: productpriceColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductpriceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *ProductpriceDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductpriceDao) Columns() ProductpriceColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductpriceDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductpriceDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductpriceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
