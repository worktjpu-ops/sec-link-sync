// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// MasterbilldftDao is the data access object for table MasterBillDft.
type MasterbilldftDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns MasterbilldftColumns // columns contains all the column names of Table for convenient usage.
}

// MasterbilldftColumns defines and stores column names for table MasterBillDft.
type MasterbilldftColumns struct {
	Autoid              string //
	SId                 string //
	StorSyb             string //
	SSyb                string //
	Billtype            string //
	Logindate           string //
	Billdate            string //
	Billtime            string //
	Billsn              string //
	Abst                string //
	Remark              string //
	UnitId              string //
	AreaId              string //
	EmpId               string //
	DeptId              string //
	SinId               string //
	SoutId              string //
	OperId              string //
	Operdate            string //
	AuditId             string //
	Auditdate           string //
	LyuserId            string //
	Pcmoney             string //
	Sumnumber           string //
	Datelimit           string //
	DateYq              string //
	Qxwar               string //
	YhMoney             string //
	YsyfMoney           string //
	ActId               string //
	ActMoney            string //
	CardMoney           string //
	YsyfRemain          string //
	Summoney            string //
	Sumdismoney         string //
	Sumtaxmoney         string //
	YusYufMoney         string //
	Jsmoney             string //
	Writejsbill         string //
	Period              string //
	Invoicetype         string //
	Invoicetypeno       string //
	Invoicetypemoney    string //
	Billstate           string //
	Transcount          string //
	Lasttranstime       string //
	Guid                string //
	Posguid             string //
	Swaptype            string //
	Tmpsyb              string //
	VipId               string //
	Discount            string //
	Integralall         string //
	Change              string //
	Paymoney            string //
	Handnextid          string //
	Billdatetime        string //
	Unitsysyf           string //
	Prttimes            string //
	Track               string //
	Sumdiffmoney        string //
	YhDiscount          string //
	Unipayno            string //
	Remarktype          string //
	Teamno              string //
	Dzsign              string //
	Makeufidapz         string //
	Ufidapzh            string //
	Ufidapzh2           string //
	Firstdate           string //
	Makeufidapzlist     string //
	ExcVipid            string //
	ExcRecdate          string //
	ExcIntegralall      string //
	ExcIntegralavail    string //
	ExcIntegral         string //
	Mutilvipcard        string //
	VipSwapintegral     string //
	VipSwapintegralm    string //
	FormerBid           string //
	Makeufidapzlist1    string //
	Ufidapzh21          string //
	Ufidapzh1           string //
	Makeufidapz1        string //
	Offsetintegral      string //
	Offsetmoney         string //
	Lastdate            string //
	VipIntegral         string //
	VipUsemoney         string //
	VipMoneyall         string //
	SybBa               string //
	OrderId             string //
	Inibill             string //
	Slemail             string //
	SybOper             string //
	Isautopos           string //
	MdformerBid         string //
	MdAutoid            string //
	WsId                string //
	Vipfinteger         string //
	Mutilholder         string //
	Mutilvipname        string //
	Sendaddid           string //
	Sendemp             string //
	Thirdpayment        string //
	Thirdpaymentmoney   string //
	Itembillno          string //
	Sumshippingmoney    string //
	Srunit              string //
	SracountId          string //
	SracountMoney       string //
	Srjsmoney           string //
	Zftype              string //
	Billsendadd         string //
	WritejsbillDsYf     string //
	Chanjetpaylistid    string //
	Mutilviplinktel     string //
	Mutilvipmobiletel   string //
	Pdano               string //
	Inputyhmoney        string //
	Address             string //
	Sendman             string //
	Linkman             string //
	Linktel             string //
	Mobiletel           string //
	Fax                 string //
	Zipcode             string //
	Cxrlmoney           string //
	Rllqmoney           string //
	Unitayus            string //
	Unitayuf            string //
	InStoreid           string //
	OutStoreid          string //
	Sendstate           string //
	Sendsmsstate        string //
	Userordersn         string //
	VipIntegralbase     string //
	VipIntegralintegral string //
	VipIntegralcardcode string //
	Jsstyle             string //
	Mobileflag          string //
	Orderno             string //
	Flagusecostprice    string //
	Detailuserorder     string //
	Multiple            string //
	Jinsuiinvoiceno     string //
	Coinpursemoney      string //
	Yanhstate           string //
	Mobilelistcout      string //
	Mobileactcout       string //
	Appimacmark         string //
}

// masterbilldftColumns holds the columns for table MasterBillDft.
var masterbilldftColumns = MasterbilldftColumns{
	Autoid:              "AutoID",
	SId:                 "s_ID",
	StorSyb:             "Stor_Syb",
	SSyb:                "s_Syb",
	Billtype:            "BillType",
	Logindate:           "LoginDate",
	Billdate:            "BillDate",
	Billtime:            "Billtime",
	Billsn:              "BillSN",
	Abst:                "Abst",
	Remark:              "Remark",
	UnitId:              "Unit_ID",
	AreaId:              "Area_ID",
	EmpId:               "Emp_ID",
	DeptId:              "Dept_ID",
	SinId:               "SIn_ID",
	SoutId:              "SOut_ID",
	OperId:              "Oper_ID",
	Operdate:            "OperDate",
	AuditId:             "Audit_ID",
	Auditdate:           "AuditDate",
	LyuserId:            "LYUser_ID",
	Pcmoney:             "PCMoney",
	Sumnumber:           "SumNumber",
	Datelimit:           "DateLimit",
	DateYq:              "Date_YQ",
	Qxwar:               "QXWar",
	YhMoney:             "YH_Money",
	YsyfMoney:           "YSYF_Money",
	ActId:               "Act_ID",
	ActMoney:            "Act_Money",
	CardMoney:           "Card_Money",
	YsyfRemain:          "YSYF_Remain",
	Summoney:            "SumMoney",
	Sumdismoney:         "SumDisMoney",
	Sumtaxmoney:         "SumTaxMoney",
	YusYufMoney:         "YUS_YUF_Money",
	Jsmoney:             "JSMoney",
	Writejsbill:         "WriteJSBill",
	Period:              "Period",
	Invoicetype:         "InvoiceType",
	Invoicetypeno:       "InvoiceTypeNO",
	Invoicetypemoney:    "InvoiceTypeMoney",
	Billstate:           "BillState",
	Transcount:          "TransCount",
	Lasttranstime:       "LastTransTime",
	Guid:                "GUID",
	Posguid:             "POSGUID",
	Swaptype:            "SwapType",
	Tmpsyb:              "tmpSyb",
	VipId:               "VIP_ID",
	Discount:            "Discount",
	Integralall:         "IntegralAll",
	Change:              "Change",
	Paymoney:            "PayMoney",
	Handnextid:          "HandNextID",
	Billdatetime:        "BillDatetime",
	Unitsysyf:           "UnitsYSYF",
	Prttimes:            "PrtTimes",
	Track:               "Track",
	Sumdiffmoney:        "SumDiffMoney",
	YhDiscount:          "Yh_Discount",
	Unipayno:            "UnipayNo",
	Remarktype:          "RemarkType",
	Teamno:              "TeamNo",
	Dzsign:              "DZSign",
	Makeufidapz:         "MakeUfidaPZ",
	Ufidapzh:            "UfidaPZH",
	Ufidapzh2:           "UfidaPZH2",
	Firstdate:           "FirstDate",
	Makeufidapzlist:     "MakeUfidaPZList",
	ExcVipid:            "Exc_VIPID",
	ExcRecdate:          "Exc_RecDate",
	ExcIntegralall:      "Exc_IntegralAll",
	ExcIntegralavail:    "Exc_IntegralAvail",
	ExcIntegral:         "Exc_Integral",
	Mutilvipcard:        "MutilVipCard",
	VipSwapintegral:     "VIP_SwapIntegral",
	VipSwapintegralm:    "VIP_SwapIntegralM",
	FormerBid:           "Former_BID",
	Makeufidapzlist1:    "MakeUfidaPZList1",
	Ufidapzh21:          "UfidaPZH21",
	Ufidapzh1:           "UfidaPZH1",
	Makeufidapz1:        "MakeUfidaPZ1",
	Offsetintegral:      "OffsetIntegral",
	Offsetmoney:         "OffsetMoney",
	Lastdate:            "LastDate",
	VipIntegral:         "VIP_Integral",
	VipUsemoney:         "VIP_UseMoney",
	VipMoneyall:         "VIP_MoneyAll",
	SybBa:               "Syb_BA",
	OrderId:             "Order_ID",
	Inibill:             "IniBill",
	Slemail:             "SLemail",
	SybOper:             "Syb_Oper",
	Isautopos:           "isAutoPos",
	MdformerBid:         "MDFormer_BID",
	MdAutoid:            "MD_AutoID",
	WsId:                "WS_ID",
	Vipfinteger:         "VIPFInteger",
	Mutilholder:         "MutilHolder",
	Mutilvipname:        "MutilVipName",
	Sendaddid:           "SendAddID",
	Sendemp:             "SendEmp",
	Thirdpayment:        "Thirdpayment",
	Thirdpaymentmoney:   "ThirdPaymentMoney",
	Itembillno:          "ItemBillNo",
	Sumshippingmoney:    "SumShippingMoney",
	Srunit:              "SRUnit",
	SracountId:          "SRAcount_ID",
	SracountMoney:       "SRAcount_Money",
	Srjsmoney:           "SRJSMoney",
	Zftype:              "ZFType",
	Billsendadd:         "BillSendAdd",
	WritejsbillDsYf:     "WriteJSBill_DS_YF",
	Chanjetpaylistid:    "ChanjetPayListID",
	Mutilviplinktel:     "MutilVIPLinktel",
	Mutilvipmobiletel:   "MutilVIPMobiletel",
	Pdano:               "PDANo",
	Inputyhmoney:        "InPutYHMoney",
	Address:             "ADDRESS",
	Sendman:             "sendMan",
	Linkman:             "LinkMan",
	Linktel:             "LinkTel",
	Mobiletel:           "MobileTel",
	Fax:                 "fax",
	Zipcode:             "zipCode",
	Cxrlmoney:           "cxRLMoney",
	Rllqmoney:           "RllqMoney",
	Unitayus:            "UnitAYuS",
	Unitayuf:            "UnitAYuF",
	InStoreid:           "In_StoreID",
	OutStoreid:          "Out_StoreID",
	Sendstate:           "SendState",
	Sendsmsstate:        "SendSMSState",
	Userordersn:         "UserOrderSN",
	VipIntegralbase:     "VIP_IntegralBase",
	VipIntegralintegral: "VIP_IntegralIntegral",
	VipIntegralcardcode: "VIP_IntegralCardCode",
	Jsstyle:             "JSStyle",
	Mobileflag:          "mobileFlag",
	Orderno:             "orderNo",
	Flagusecostprice:    "FlagUseCostPrice",
	Detailuserorder:     "DetailUserOrder",
	Multiple:            "multiple",
	Jinsuiinvoiceno:     "JinSuiInvoiceNO",
	Coinpursemoney:      "CoinPurseMoney",
	Yanhstate:           "YanHstate",
	Mobilelistcout:      "MobileListCout",
	Mobileactcout:       "MobileActCout",
	Appimacmark:         "AppIMacMark",
}

// NewMasterbilldftDao creates and returns a new DAO object for table data access.
func NewMasterbilldftDao() *MasterbilldftDao {
	return &MasterbilldftDao{
		group:   "default",
		table:   "MasterBillDft",
		columns: masterbilldftColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *MasterbilldftDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *MasterbilldftDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *MasterbilldftDao) Columns() MasterbilldftColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *MasterbilldftDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *MasterbilldftDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *MasterbilldftDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
