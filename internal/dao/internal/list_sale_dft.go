// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ListsaledftDao is the data access object for table ListSaleDft.
type ListsaledftDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns ListsaledftColumns // columns contains all the column names of Table for convenient usage.
}

// ListsaledftColumns defines and stores column names for table ListSaleDft.
type ListsaledftColumns struct {
	Autoid            string //
	ListId            string //
	BillId            string //
	StorId            string //
	ProdId            string //
	ProdNumber        string //
	ProdProddw        string //
	ProdPrice         string //
	ProdMoney         string //
	Discount          string //
	Disprice          string //
	Dismoney          string //
	Dismoney0         string //
	Tax               string //
	Taxprice          string //
	Taxmoney          string //
	Taxmoney0         string //
	Remark            string //
	Sernumber         string //
	Outfactorydate    string //
	DzyhDate          string //
	ProdOrder         string //
	PdwRatio          string //
	PdwNum            string //
	Costprice         string //
	Costmoney         string //
	Inorout           string //
	ProdDdid          string //
	Tmpsyb            string //
	Teamno            string //
	Dzsign            string //
	ZsSyb             string //
	Promotion         string //
	Mutilcode         string //
	RetailPrice       string //
	Diffmoney         string //
	Jsmoney           string //
	Writejsbill       string //
	Zerosyb           string //
	Usevipsyb         string //
	Dwratio           string //
	Prodquantity      string //
	Dwratio1          string //
	Assistant1        string //
	Dwratio2          string //
	Assistant2        string //
	Addprod           string //
	Remark1           string //
	Remark2           string //
	Remark3           string //
	Endfulllifedate   string //
	Bignum            string //
	Midnum            string //
	Letnum            string //
	Free1             string //
	Free2             string //
	Ifba              string //
	Arrivenumber      string //
	ProdNumber2       string //
	ProdProddw2       string //
	PdwRatio2         string //
	Groupid           string //
	Lowmoney          string //
	Upintegral        string //
	Integralall       string //
	Baseintegralmoney string //
	Baseintegral      string //
	ProdBasenumber    string //
	Thnumber1         string //
	MdlistId          string //
	Arrivemoney       string //
	ProdDdbillid      string //
	BjdDdid           string //
	Advsyb            string //
	AdvId             string //
	Canintegralmoney  string //
	Integraltimes     string //
	Property          string //
	RBillsn           string //
	Userordersn       string //
	Jsnumber          string //
	Remark4           string //
	Remark5           string //
	Unitlogprice      string //
	Checkqty          string //
}

// listsaledftColumns holds the columns for table ListSaleDft.
var listsaledftColumns = ListsaledftColumns{
	Autoid:            "AutoID",
	ListId:            "List_ID",
	BillId:            "Bill_ID",
	StorId:            "Stor_ID",
	ProdId:            "Prod_ID",
	ProdNumber:        "Prod_Number",
	ProdProddw:        "Prod_ProdDw",
	ProdPrice:         "Prod_Price",
	ProdMoney:         "Prod_Money",
	Discount:          "Discount",
	Disprice:          "DisPrice",
	Dismoney:          "DisMoney",
	Dismoney0:         "DisMoney0",
	Tax:               "Tax",
	Taxprice:          "TaxPrice",
	Taxmoney:          "TaxMoney",
	Taxmoney0:         "TaxMoney0",
	Remark:            "Remark",
	Sernumber:         "SerNumber",
	Outfactorydate:    "OutFactoryDate",
	DzyhDate:          "DZYH_Date",
	ProdOrder:         "Prod_Order",
	PdwRatio:          "pDW_Ratio",
	PdwNum:            "pDW_Num",
	Costprice:         "CostPrice",
	Costmoney:         "CostMoney",
	Inorout:           "InorOut",
	ProdDdid:          "Prod_DDID",
	Tmpsyb:            "tmpSyb",
	Teamno:            "TeamNo",
	Dzsign:            "DZSign",
	ZsSyb:             "ZS_Syb",
	Promotion:         "Promotion",
	Mutilcode:         "MutilCode",
	RetailPrice:       "Retail_Price",
	Diffmoney:         "DiffMoney",
	Jsmoney:           "JSMoney",
	Writejsbill:       "WriteJSBill",
	Zerosyb:           "ZeroSyb",
	Usevipsyb:         "UseVIPSyb",
	Dwratio:           "DWRatio",
	Prodquantity:      "ProdQuantity",
	Dwratio1:          "DWRatio1",
	Assistant1:        "Assistant1",
	Dwratio2:          "DWRatio2",
	Assistant2:        "Assistant2",
	Addprod:           "AddProd",
	Remark1:           "Remark1",
	Remark2:           "Remark2",
	Remark3:           "Remark3",
	Endfulllifedate:   "EndFullLifeDate",
	Bignum:            "BigNum",
	Midnum:            "MidNum",
	Letnum:            "LetNum",
	Free1:             "Free1",
	Free2:             "Free2",
	Ifba:              "IfBA",
	Arrivenumber:      "ArriveNumber",
	ProdNumber2:       "Prod_Number2",
	ProdProddw2:       "Prod_ProdDw2",
	PdwRatio2:         "pDW_Ratio2",
	Groupid:           "Groupid",
	Lowmoney:          "LowMoney",
	Upintegral:        "UpIntegral",
	Integralall:       "IntegralAll",
	Baseintegralmoney: "BaseIntegralMoney",
	Baseintegral:      "BaseIntegral",
	ProdBasenumber:    "Prod_BaseNumber",
	Thnumber1:         "THNumber_1",
	MdlistId:          "MDList_ID",
	Arrivemoney:       "ArriveMoney",
	ProdDdbillid:      "Prod_DDBillID",
	BjdDdid:           "BJD_DDID",
	Advsyb:            "AdvSyb",
	AdvId:             "ADV_ID",
	Canintegralmoney:  "CanIntegralMoney",
	Integraltimes:     "IntegralTimes",
	Property:          "Property",
	RBillsn:           "R_BillSN",
	Userordersn:       "UserOrderSN",
	Jsnumber:          "JSNumber",
	Remark4:           "Remark4",
	Remark5:           "Remark5",
	Unitlogprice:      "UnitLogPrice",
	Checkqty:          "CheckQty",
}

// NewListsaledftDao creates and returns a new DAO object for table data access.
func NewListsaledftDao() *ListsaledftDao {
	return &ListsaledftDao{
		group:   "default",
		table:   "ListSaleDft",
		columns: listsaledftColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ListsaledftDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *ListsaledftDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ListsaledftDao) Columns() ListsaledftColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ListsaledftDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ListsaledftDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ListsaledftDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
