// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Listsale is the golang structure for table ListSale.
type Listsale struct {
	ListId            int         `json:"list_id"             orm:"List_ID"           ` //
	BillId            int         `json:"bill_id"             orm:"Bill_ID"           ` //
	StorId            int         `json:"stor_id"             orm:"Stor_ID"           ` //
	SsId              int         `json:"ss_id"               orm:"Ss_ID"             ` //
	ProdId            int         `json:"prod_id"             orm:"Prod_ID"           ` //
	ProdNumber        float64     `json:"prod_number"         orm:"Prod_Number"       ` //
	ProdProddw        int         `json:"prod_prod_dw"        orm:"Prod_ProdDw"       ` //
	PdwRatio          float64     `json:"pdw_ratio"           orm:"pDW_Ratio"         ` //
	PdwNum            float64     `json:"pdw_num"             orm:"pDW_Num"           ` //
	Costprice         float64     `json:"cost_price"          orm:"CostPrice"         ` //
	Costmoney         float64     `json:"cost_money"          orm:"CostMoney"         ` //
	ProdPrice         float64     `json:"prod_price"          orm:"Prod_Price"        ` //
	ProdMoney         float64     `json:"prod_money"          orm:"Prod_Money"        ` //
	Discount          float64     `json:"discount"            orm:"Discount"          ` //
	Disprice          float64     `json:"dis_price"           orm:"DisPrice"          ` //
	Dismoney          float64     `json:"dis_money"           orm:"DisMoney"          ` //
	Dismoney0         float64     `json:"dis_money_0"         orm:"DisMoney0"         ` //
	Tax               float64     `json:"tax"                 orm:"Tax"               ` //
	Taxprice          float64     `json:"tax_price"           orm:"TaxPrice"          ` //
	Taxmoney          float64     `json:"tax_money"           orm:"TaxMoney"          ` //
	Taxmoney0         float64     `json:"tax_money_0"         orm:"TaxMoney0"         ` //
	Remark            string      `json:"remark"              orm:"Remark"            ` //
	Sernumber         string      `json:"ser_number"          orm:"SerNumber"         ` //
	Outfactorydate    string      `json:"out_factory_date"    orm:"OutFactoryDate"    ` //
	DzyhDate          string      `json:"dzyh_date"           orm:"DZYH_Date"         ` //
	ProdOrder         int         `json:"prod_order"          orm:"Prod_Order"        ` //
	Period            int         `json:"period"              orm:"Period"            ` //
	Inorout           int         `json:"inor_out"            orm:"InorOut"           ` //
	ProdDdid          int         `json:"prod_ddid"           orm:"Prod_DDID"         ` //
	Tmpsyb            int         `json:"tmp_syb"             orm:"tmpSyb"            ` //
	Dftdid            int         `json:"dft_did"             orm:"dftDID"            ` //
	Teamno            int         `json:"team_no"             orm:"TeamNo"            ` //
	Dzsign            bool        `json:"dz_sign"             orm:"DZSign"            ` //
	ZsSyb             bool        `json:"zs_syb"              orm:"ZS_Syb"            ` //
	Promotion         string      `json:"promotion"           orm:"Promotion"         ` //
	Mutilcode         string      `json:"mutil_code"          orm:"MutilCode"         ` //
	RetailPrice       float64     `json:"retail_price"        orm:"Retail_Price"      ` //
	Diffmoney         float64     `json:"diff_money"          orm:"DiffMoney"         ` //
	Jsmoney           float64     `json:"js_money"            orm:"JSMoney"           ` //
	Writejsbill       int         `json:"write_js_bill"       orm:"WriteJSBill"       ` //
	Zerosyb           int         `json:"zero_syb"            orm:"ZeroSyb"           ` //
	Usevipsyb         int         `json:"use_vip_syb"         orm:"UseVIPSyb"         ` //
	Dwratio           string      `json:"dw_ratio"            orm:"DWRatio"           ` //
	Prodquantity      string      `json:"prod_quantity"       orm:"ProdQuantity"      ` //
	Dwratio1          string      `json:"dw_ratio_1"          orm:"DWRatio1"          ` //
	Assistant1        string      `json:"assistant_1"         orm:"Assistant1"        ` //
	Dwratio2          string      `json:"dw_ratio_2"          orm:"DWRatio2"          ` //
	Assistant2        string      `json:"assistant_2"         orm:"Assistant2"        ` //
	Addprod           bool        `json:"add_prod"            orm:"AddProd"           ` //
	Remark1           string      `json:"remark_1"            orm:"Remark1"           ` //
	Remark2           string      `json:"remark_2"            orm:"Remark2"           ` //
	Remark3           string      `json:"remark_3"            orm:"Remark3"           ` //
	Endfulllifedate   string      `json:"end_full_life_date"  orm:"EndFullLifeDate"   ` //
	Bignum            float64     `json:"big_num"             orm:"BigNum"            ` //
	Midnum            float64     `json:"mid_num"             orm:"MidNum"            ` //
	Letnum            float64     `json:"let_num"             orm:"LetNum"            ` //
	Free1             int         `json:"free_1"              orm:"Free1"             ` //
	Free2             int         `json:"free_2"              orm:"Free2"             ` //
	Ifba              int         `json:"if_ba"               orm:"IfBA"              ` //
	Arrivenumber      float64     `json:"arrive_number"       orm:"ArriveNumber"      ` //
	ProdNumber2       float64     `json:"prod_number_2"       orm:"Prod_Number2"      ` //
	ProdProddw2       int         `json:"prod_prod_dw_2"      orm:"Prod_ProdDw2"      ` //
	PdwRatio2         float64     `json:"pdw_ratio_2"         orm:"pDW_Ratio2"        ` //
	Groupid           int         `json:"groupid"             orm:"Groupid"           ` //
	Lowmoney          float64     `json:"low_money"           orm:"LowMoney"          ` //
	Upintegral        float64     `json:"up_integral"         orm:"UpIntegral"        ` //
	Integralall       float64     `json:"integral_all"        orm:"IntegralAll"       ` //
	Baseintegralmoney float64     `json:"base_integral_money" orm:"BaseIntegralMoney" ` //
	Baseintegral      float64     `json:"base_integral"       orm:"BaseIntegral"      ` //
	Remark4           float64     `json:"remark_4"            orm:"Remark4"           ` //
	Remark5           float64     `json:"remark_5"            orm:"Remark5"           ` //
	ProdBasenumber    float64     `json:"prod_base_number"    orm:"Prod_BaseNumber"   ` //
	Thnumber1         float64     `json:"th_number_1"         orm:"THNumber_1"        ` //
	MdlistId          int         `json:"md_list_id"          orm:"MDList_ID"         ` //
	Arrivemoney       float64     `json:"arrive_money"        orm:"ArriveMoney"       ` //
	ProdDdbillid      int         `json:"prod_dd_bill_id"     orm:"Prod_DDBillID"     ` //
	Invoicetypeno     string      `json:"invoice_type_no"     orm:"InvoiceTypeNO"     ` //
	Invoicetypemoney  float64     `json:"invoice_type_money"  orm:"InvoiceTypeMoney"  ` //
	Invoicetype       string      `json:"invoice_type"        orm:"InvoiceType"       ` //
	Invoiceflag       bool        `json:"invoiceflag"         orm:"Invoiceflag"       ` //
	BjdDdid           int         `json:"bjd_ddid"            orm:"BJD_DDID"          ` //
	AdvId             int         `json:"adv_id"              orm:"ADV_ID"            ` //
	Canintegralmoney  float64     `json:"can_integral_money"  orm:"CanIntegralMoney"  ` //
	Integraltimes     float64     `json:"integral_times"      orm:"IntegralTimes"     ` //
	Property          string      `json:"property"            orm:"Property"          ` //
	Cxrlmoney         float64     `json:"cx_rl_money"         orm:"cxRlMoney"         ` //
	Rllqmoney         float64     `json:"rllq_money"          orm:"RllqMoney"         ` //
	Invoicedate       string      `json:"invoice_date"        orm:"InvoiceDate"       ` //
	RBillsn           string      `json:"r_bill_sn"           orm:"R_BillSN"          ` //
	Userordersn       string      `json:"user_order_sn"       orm:"UserOrderSN"       ` //
	Jsnumber          float64     `json:"js_number"           orm:"JSNumber"          ` //
	Rver              *gtime.Time `json:"r_ver"               orm:"rVer"              ` //
	Unitlogprice      float64     `json:"unit_log_price"      orm:"UnitLogPrice"      ` //
	Checkqty          float64     `json:"check_qty"           orm:"CheckQty"          ` //
}
