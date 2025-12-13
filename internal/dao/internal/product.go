// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductDao is the data access object for table Product.
type ProductDao struct {
	table   string         // table is the underlying table name of the DAO.
	group   string         // group is the database configuration group name of current DAO.
	columns ProductColumns // columns contains all the column names of Table for convenient usage.
}

// ProductColumns defines and stores column names for table Product.
type ProductColumns struct {
	SId               string //
	SFullid           string //
	SParentid         string //
	SLayer            string //
	SSoncount         string //
	SSonall           string //
	SSyb              string //
	UCode             string //
	UName             string //
	UAlias            string //
	UFastcode         string //
	URemark           string //
	Proddw            string //
	Prodspec          string //
	Prodtype          string //
	Prodarea          string //
	Barcode           string //
	Barcodestyle      string //
	Photo             string //
	ProdclassId       string //
	ColorSize         string //
	ColorgroupId      string //
	SizegroupId       string //
	Costmethod        string //
	Preprice1         string //
	Preprice2         string //
	Preprice3         string //
	Preprice4         string //
	Preprice5         string //
	Preprice6         string //
	Rectinprice       string //
	Rectoutprice      string //
	Deducttype        string //
	Deduct            string //
	Fulllifedate      string //
	Advday            string //
	Prodstop          string //
	Lowprice          string //
	BrandId           string //
	SeasonId          string //
	ChangSyb          string //
	Assitunit1Id      string //
	Assitunit1Rate    string //
	Assitunit1Name    string //
	Assitunit2Id      string //
	Assitunit2Rate    string //
	Assitunit2Name    string //
	Back1             string //
	Back2             string //
	Back3             string //
	Otheruse          string //
	Addprod           string //
	BackupId          string //
	Insteadprodid     string //
	CBizhubIsmodified string //
	Sccs              string //
	Yyzz              string //
	Swdjz             string //
	Wsykz             string //
	Zjbgh             string //
	Scxkz             string //
	Pzwh              string //
	Gsbah             string //
	Neturl            string //
	Fulllifestr       string //
	Sfzjxs            string //
	ExportFlg         string //
	Forceser          string //
	Prodclass         string //
	Gsyyzzyxq         string //
	Wsxkyxq           string //
	Scxkyxq           string //
	Zjbgyxq           string //
	SnSyb             string //
	Ifba              string //
	Sccsdd            string //
	Sccslxfs          string //
	FxtCode           string //
	FxtName           string //
	FxtIsadd          string //
	FxtProdtype       string //
	Seconddw          string //
	Secondrate        string //
	SuppunitId        string //
	Back4             string //
	Back5             string //
	Back6             string //
	Back7             string //
	Back8             string //
	Back9             string //
	Back10            string //
	Vipprice          string //
	Minimumorder      string //
	Prodstatus        string //
	Ifintegral        string //
	Integral          string //
	Preprice7         string //
	Preprice8         string //
	Preprice9         string //
	Preprice10        string //
	Preprice11        string //
	Goodtypeid        string //
	SCheckedit        string //
	Additionalpicfile string //
	Additionalsrcfile string //
	Gtype             string //
	Ismall            string //
	Createddate       string //
	ProdZs            string //
	Delivery          string //
	Qc                string //
}

// productColumns holds the columns for table Product.
var productColumns = ProductColumns{
	SId:               "s_ID",
	SFullid:           "s_FullID",
	SParentid:         "s_ParentID",
	SLayer:            "s_Layer",
	SSoncount:         "s_SonCount",
	SSonall:           "s_SonAll",
	SSyb:              "s_Syb",
	UCode:             "u_Code",
	UName:             "u_Name",
	UAlias:            "u_Alias",
	UFastcode:         "u_FastCode",
	URemark:           "u_Remark",
	Proddw:            "ProdDW",
	Prodspec:          "ProdSpec",
	Prodtype:          "ProdType",
	Prodarea:          "ProdArea",
	Barcode:           "BarCode",
	Barcodestyle:      "BarCodeStyle",
	Photo:             "Photo",
	ProdclassId:       "ProdClass_ID",
	ColorSize:         "Color_Size",
	ColorgroupId:      "ColorGroup_ID",
	SizegroupId:       "SizeGroup_ID",
	Costmethod:        "CostMethod",
	Preprice1:         "PrePrice1",
	Preprice2:         "PrePrice2",
	Preprice3:         "PrePrice3",
	Preprice4:         "PrePrice4",
	Preprice5:         "PrePrice5",
	Preprice6:         "PrePrice6",
	Rectinprice:       "RectInPrice",
	Rectoutprice:      "RectOutPrice",
	Deducttype:        "DeductType",
	Deduct:            "Deduct",
	Fulllifedate:      "FullLifeDate",
	Advday:            "AdvDay",
	Prodstop:          "Prodstop",
	Lowprice:          "LowPrice",
	BrandId:           "Brand_ID",
	SeasonId:          "Season_ID",
	ChangSyb:          "Chang_Syb",
	Assitunit1Id:      "AssitUnit1ID",
	Assitunit1Rate:    "AssitUnit1Rate",
	Assitunit1Name:    "Assitunit1Name",
	Assitunit2Id:      "AssitUnit2ID",
	Assitunit2Rate:    "AssitUnit2Rate",
	Assitunit2Name:    "Assitunit2Name",
	Back1:             "Back1",
	Back2:             "Back2",
	Back3:             "Back3",
	Otheruse:          "OtherUse",
	Addprod:           "AddProd",
	BackupId:          "Backup_ID",
	Insteadprodid:     "InsteadProdID",
	CBizhubIsmodified: "C_BIZHUB_ISMODIFIED",
	Sccs:              "SCCS",
	Yyzz:              "YYZZ",
	Swdjz:             "SWDJZ",
	Wsykz:             "WSYKZ",
	Zjbgh:             "ZJBGH",
	Scxkz:             "SCXKZ",
	Pzwh:              "PZWH",
	Gsbah:             "GSBAH",
	Neturl:            "NetURL",
	Fulllifestr:       "FullLifeStr",
	Sfzjxs:            "SfZjxs",
	ExportFlg:         "Export_Flg",
	Forceser:          "ForceSer",
	Prodclass:         "ProdClass",
	Gsyyzzyxq:         "GSYYZZYXQ",
	Wsxkyxq:           "WSXKYXQ",
	Scxkyxq:           "SCXKYXQ",
	Zjbgyxq:           "ZJBGYXQ",
	SnSyb:             "SN_Syb",
	Ifba:              "IfBA",
	Sccsdd:            "SCCSDD",
	Sccslxfs:          "SCCSLXFS",
	FxtCode:           "Fxt_code",
	FxtName:           "Fxt_name",
	FxtIsadd:          "Fxt_isAdd",
	FxtProdtype:       "FXT_prodType",
	Seconddw:          "SecondDW",
	Secondrate:        "SecondRate",
	SuppunitId:        "SuppUnit_ID",
	Back4:             "Back4",
	Back5:             "Back5",
	Back6:             "Back6",
	Back7:             "Back7",
	Back8:             "Back8",
	Back9:             "Back9",
	Back10:            "Back10",
	Vipprice:          "VipPrice",
	Minimumorder:      "MinimumOrder",
	Prodstatus:        "ProdStatus",
	Ifintegral:        "IfIntegral",
	Integral:          "Integral",
	Preprice7:         "PrePrice7",
	Preprice8:         "PrePrice8",
	Preprice9:         "PrePrice9",
	Preprice10:        "PrePrice10",
	Preprice11:        "PrePrice11",
	Goodtypeid:        "GoodTypeID",
	SCheckedit:        "s_checkEdit",
	Additionalpicfile: "additionalPicFile",
	Additionalsrcfile: "additionalSrcFile",
	Gtype:             "Gtype",
	Ismall:            "isMall",
	Createddate:       "CreatedDate",
	ProdZs:            "Prod_ZS",
	Delivery:          "Delivery",
	Qc:                "QC",
}

// NewProductDao creates and returns a new DAO object for table data access.
func NewProductDao() *ProductDao {
	return &ProductDao{
		group:   "default",
		table:   "Product",
		columns: productColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *ProductDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductDao) Columns() ProductColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
