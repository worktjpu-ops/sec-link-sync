// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// MasterbillDao is the data access object for table MasterBill.
type MasterbillDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns MasterbillColumns // columns contains all the column names of Table for convenient usage.
}

// MasterbillColumns defines and stores column names for table MasterBill.
type MasterbillColumns struct {
	Autoid              string //
	SId                 string //
	StorSyb             string //
	SSyb                string //
	Billtype            string //
	Logindate           string //
	Reddate             string //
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
	Sumcostmoney        string //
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
	Performstatus       string //
	Transcount          string //
	Lasttranstime       string //
	Guid                string //
	Posguid             string //
	Teamno              string //
	Dzsign              string //
	Swaptype            string //
	Tmpsyb              string //
	Redoldid            string //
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
	Makeufidapz         string //
	Ufidapzh            string //
	Ufidapzh2           string //
	Makeufidapzlist     string //
	Firstdate           string //
	Unipayno            string //
	Remarktype          string //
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
	MdformerBid         string //
	MdAutoid            string //
	WsId                string //
	Isupsjz             string //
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
	Dftid               string //
	Billrule            string //
	Isautopos           string //
	MdUptype            string //
	Chanjetpaylistid    string //
	Mutilviplinktel     string //
	Mutilvipmobiletel   string //
	Inputyhmoney        string //
	Address             string //
	Sendman             string //
	Linkman             string //
	Linktel             string //
	Mobiletel           string //
	Fax                 string //
	Zipcode             string //
	Pdano               string //
	Cxrlmoney           string //
	Rllqmoney           string //
	Unitayus            string //
	Unitayuf            string //
	Invoicedate         string //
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
	Rver                string //
	MdManagebillid      string //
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

// masterbillColumns holds the columns for table MasterBill.
var masterbillColumns = MasterbillColumns{
	Autoid:              "AutoID",
	SId:                 "s_ID",
	StorSyb:             "Stor_Syb",
	SSyb:                "s_Syb",
	Billtype:            "BillType",
	Logindate:           "LoginDate",
	Reddate:             "RedDate",
	Billdate:            "BillDate",
	Billtime:            "BillTime",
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
	Sumcostmoney:        "SumCostMoney",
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
	Performstatus:       "Performstatus",
	Transcount:          "TransCount",
	Lasttranstime:       "LastTransTime",
	Guid:                "GUID",
	Posguid:             "POSGUID",
	Teamno:              "TeamNo",
	Dzsign:              "DZSign",
	Swaptype:            "SwapType",
	Tmpsyb:              "tmpSyb",
	Redoldid:            "RedOldID",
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
	Makeufidapz:         "MakeUfidaPZ",
	Ufidapzh:            "UfidaPZH",
	Ufidapzh2:           "UfidaPZH2",
	Makeufidapzlist:     "MakeUfidaPZList",
	Firstdate:           "FirstDate",
	Unipayno:            "UnipayNo",
	Remarktype:          "RemarkType",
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
	MdformerBid:         "MDFormer_BID",
	MdAutoid:            "MD_AutoID",
	WsId:                "WS_ID",
	Isupsjz:             "IsUpSJZ",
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
	Dftid:               "dftid",
	Billrule:            "BillRule",
	Isautopos:           "isAutoPos",
	MdUptype:            "MD_UpType",
	Chanjetpaylistid:    "ChanjetPayListID",
	Mutilviplinktel:     "MutilVIPLinktel",
	Mutilvipmobiletel:   "MutilVIPMobiletel",
	Inputyhmoney:        "InPutYHMoney",
	Address:             "ADDRESS",
	Sendman:             "sendMan",
	Linkman:             "LinkMan",
	Linktel:             "LinkTel",
	Mobiletel:           "MobileTel",
	Fax:                 "fax",
	Zipcode:             "zipCode",
	Pdano:               "PDANo",
	Cxrlmoney:           "cxRLMoney",
	Rllqmoney:           "RllqMoney",
	Unitayus:            "UnitAYuS",
	Unitayuf:            "UnitAYuF",
	Invoicedate:         "InvoiceDate",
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
	Rver:                "rVer",
	MdManagebillid:      "MD_ManageBillID",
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

// NewMasterbillDao creates and returns a new DAO object for table data access.
func NewMasterbillDao() *MasterbillDao {
	return &MasterbillDao{
		group:   "default",
		table:   "MasterBill",
		columns: masterbillColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *MasterbillDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *MasterbillDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *MasterbillDao) Columns() MasterbillColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *MasterbillDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *MasterbillDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *MasterbillDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
