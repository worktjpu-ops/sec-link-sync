// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Masterbilldft is the golang structure for table MasterBillDft.
type Masterbilldft struct {
	Autoid              int         `json:"auto_id"                orm:"AutoID"               ` // 自动编号
	SId                 int         `json:"s_id"                   orm:"s_ID"                 ` //
	StorSyb             int         `json:"stor_syb"               orm:"Stor_Syb"             ` // 单据类影响标志（0、正常库存 1、委托 2、受托）
	SSyb                int         `json:"s_syb"                  orm:"s_Syb"                ` // 状态（0系统 1增加 -1删除）
	Billtype            int         `json:"bill_type"              orm:"BillType"             ` // 单据类型
	Logindate           string      `json:"login_date"             orm:"LoginDate"            ` //
	Billdate            string      `json:"bill_date"              orm:"BillDate"             ` // 单据日期
	Billtime            string      `json:"billtime"               orm:"Billtime"             ` // 单据时间
	Billsn              string      `json:"bill_sn"                orm:"BillSN"               ` // 单据编号
	Abst                string      `json:"abst"                   orm:"Abst"                 ` // 摘要
	Remark              string      `json:"remark"                 orm:"Remark"               ` // 备注
	UnitId              int         `json:"unit_id"                orm:"Unit_ID"              ` // 往来单位ID
	AreaId              int         `json:"area_id"                orm:"Area_ID"              ` // 往来单位区域ID
	EmpId               int         `json:"emp_id"                 orm:"Emp_ID"               ` // 经办人ID
	DeptId              int         `json:"dept_id"                orm:"Dept_ID"              ` // 经办人部门ID
	SinId               int         `json:"s_in_id"                orm:"SIn_ID"               ` // 入库仓库ID
	SoutId              int         `json:"s_out_id"               orm:"SOut_ID"              ` // 出库仓库ID
	OperId              int         `json:"oper_id"                orm:"Oper_ID"              ` // 制单人ID
	Operdate            string      `json:"oper_date"              orm:"OperDate"             ` // 制单日期
	AuditId             int         `json:"audit_id"               orm:"Audit_ID"             ` // 审核人ID
	Auditdate           string      `json:"audit_date"             orm:"AuditDate"            ` // 审核日期
	LyuserId            int         `json:"ly_user_id"             orm:"LYUser_ID"            ` // 领用人ID
	Pcmoney             float64     `json:"pc_money"               orm:"PCMoney"              ` // 赔偿金额
	Sumnumber           float64     `json:"sum_number"             orm:"SumNumber"            ` // 总数量
	Datelimit           string      `json:"date_limit"             orm:"DateLimit"            ` // 日期限制
	DateYq              string      `json:"date_yq"                orm:"Date_YQ"              ` // 日期范围
	Qxwar               int         `json:"qx_war"                 orm:"QXWar"                ` //
	YhMoney             float64     `json:"yh_money"               orm:"YH_Money"             ` // 优惠金额
	YsyfMoney           float64     `json:"ysyf_money"             orm:"YSYF_Money"           ` // 应收应付金额
	ActId               int         `json:"act_id"                 orm:"Act_ID"               ` // 会计科目ID
	ActMoney            float64     `json:"act_money"              orm:"Act_Money"            ` // 收款金额
	CardMoney           float64     `json:"card_money"             orm:"Card_Money"           ` // 储值卡支付金额
	YsyfRemain          float64     `json:"ysyf_remain"            orm:"YSYF_Remain"          ` // 应收应付余额
	Summoney            float64     `json:"sum_money"              orm:"SumMoney"             ` // 总金额
	Sumdismoney         float64     `json:"sum_dis_money"          orm:"SumDisMoney"          ` // 折后金额
	Sumtaxmoney         float64     `json:"sum_tax_money"          orm:"SumTaxMoney"          ` // 含税金额
	YusYufMoney         float64     `json:"yus_yuf_money"          orm:"YUS_YUF_Money"        ` // 预收预付金额
	Jsmoney             float64     `json:"js_money"               orm:"JSMoney"              ` // 结算金额
	Writejsbill         int         `json:"write_js_bill"          orm:"WriteJSBill"          ` //
	Period              int         `json:"period"                 orm:"Period"               ` // 会计期间
	Invoicetype         string      `json:"invoice_type"           orm:"InvoiceType"          ` // 凭证类别
	Invoicetypeno       string      `json:"invoice_type_no"        orm:"InvoiceTypeNO"        ` // 发票号
	Invoicetypemoney    float64     `json:"invoice_type_money"     orm:"InvoiceTypeMoney"     ` // 发票金额
	Billstate           int         `json:"bill_state"             orm:"BillState"            ` // 单据状态
	Transcount          int         `json:"trans_count"            orm:"TransCount"           ` // 上传次数
	Lasttranstime       *gtime.Time `json:"last_trans_time"        orm:"LastTransTime"        ` // 最后上传时间
	Guid                string      `json:"guid"                   orm:"GUID"                 ` // 流水号
	Posguid             string      `json:"posguid"                orm:"POSGUID"              ` // 门店流水号
	Swaptype            int         `json:"swap_type"              orm:"SwapType"             ` // 转换类型
	Tmpsyb              int         `json:"tmp_syb"                orm:"tmpSyb"               ` // 临时标志（信用额度），用于过账时客户端交互的回答（信用额度），用于过账时客户端交互的回答
	VipId               int         `json:"vip_id"                 orm:"VIP_ID"               ` // 会员卡ID
	Discount            float64     `json:"discount"               orm:"Discount"             ` // 折扣
	Integralall         float64     `json:"integral_all"           orm:"IntegralAll"          ` // 累积积分
	Change              float64     `json:"change"                 orm:"Change"               ` // 换货数量
	Paymoney            float64     `json:"pay_money"              orm:"PayMoney"             ` // 付款金额
	Handnextid          int         `json:"hand_next_id"           orm:"HandNextID"           ` // 交班下一ID
	Billdatetime        *gtime.Time `json:"bill_datetime"          orm:"BillDatetime"         ` // 单据日期
	Unitsysyf           float64     `json:"units_ysyf"             orm:"UnitsYSYF"            ` // 往来应收应付
	Prttimes            int         `json:"prt_times"              orm:"PrtTimes"             ` // 打印次数
	Track               bool        `json:"track"                  orm:"Track"                ` // 价格跟踪
	Sumdiffmoney        float64     `json:"sum_diff_money"         orm:"SumDiffMoney"         ` // 总差价
	YhDiscount          float64     `json:"yh_discount"            orm:"Yh_Discount"          ` // 优惠折扣
	Unipayno            string      `json:"unipay_no"              orm:"UnipayNo"             ` // 往来付款账号
	Remarktype          string      `json:"remark_type"            orm:"RemarkType"           ` // 备注类型
	Teamno              int         `json:"team_no"                orm:"TeamNo"               ` // 对账组号
	Dzsign              bool        `json:"dz_sign"                orm:"DZSign"               ` // 对账标识
	Makeufidapz         string      `json:"make_ufida_pz"          orm:"MakeUfidaPZ"          ` //
	Ufidapzh            string      `json:"ufida_pzh"              orm:"UfidaPZH"             ` //
	Ufidapzh2           string      `json:"ufida_pzh_2"            orm:"UfidaPZH2"            ` //
	Firstdate           string      `json:"first_date"             orm:"FirstDate"            ` //
	Makeufidapzlist     string      `json:"make_ufida_pz_list"     orm:"MakeUfidaPZList"      ` //
	ExcVipid            int         `json:"exc_vipid"              orm:"Exc_VIPID"            ` //
	ExcRecdate          string      `json:"exc_rec_date"           orm:"Exc_RecDate"          ` //
	ExcIntegralall      float64     `json:"exc_integral_all"       orm:"Exc_IntegralAll"      ` //
	ExcIntegralavail    float64     `json:"exc_integral_avail"     orm:"Exc_IntegralAvail"    ` //
	ExcIntegral         float64     `json:"exc_integral"           orm:"Exc_Integral"         ` //
	Mutilvipcard        string      `json:"mutil_vip_card"         orm:"MutilVipCard"         ` //
	VipSwapintegral     float64     `json:"vip_swap_integral"      orm:"VIP_SwapIntegral"     ` //
	VipSwapintegralm    float64     `json:"vip_swap_integral_m"    orm:"VIP_SwapIntegralM"    ` //
	FormerBid           int         `json:"former_bid"             orm:"Former_BID"           ` //
	Makeufidapzlist1    string      `json:"make_ufida_pz_list_1"   orm:"MakeUfidaPZList1"     ` //
	Ufidapzh21          string      `json:"ufida_pzh_21"           orm:"UfidaPZH21"           ` //
	Ufidapzh1           string      `json:"ufida_pzh_1"            orm:"UfidaPZH1"            ` //
	Makeufidapz1        string      `json:"make_ufida_pz_1"        orm:"MakeUfidaPZ1"         ` //
	Offsetintegral      int         `json:"offset_integral"        orm:"OffsetIntegral"       ` //
	Offsetmoney         float64     `json:"offset_money"           orm:"OffsetMoney"          ` //
	Lastdate            string      `json:"last_date"              orm:"LastDate"             ` //
	VipIntegral         float64     `json:"vip_integral"           orm:"VIP_Integral"         ` //
	VipUsemoney         float64     `json:"vip_use_money"          orm:"VIP_UseMoney"         ` //
	VipMoneyall         float64     `json:"vip_money_all"          orm:"VIP_MoneyAll"         ` //
	SybBa               int         `json:"syb_ba"                 orm:"Syb_BA"               ` //
	OrderId             int         `json:"order_id"               orm:"Order_ID"             ` //
	Inibill             int         `json:"ini_bill"               orm:"IniBill"              ` //
	Slemail             int         `json:"s_lemail"               orm:"SLemail"              ` //
	SybOper             int         `json:"syb_oper"               orm:"Syb_Oper"             ` //
	Isautopos           int         `json:"is_auto_pos"            orm:"isAutoPos"            ` //
	MdformerBid         int         `json:"md_former_bid"          orm:"MDFormer_BID"         ` //
	MdAutoid            int         `json:"md_auto_id"             orm:"MD_AutoID"            ` //
	WsId                int         `json:"ws_id"                  orm:"WS_ID"                ` //
	Vipfinteger         float64     `json:"vipf_integer"           orm:"VIPFInteger"          ` //
	Mutilholder         string      `json:"mutil_holder"           orm:"MutilHolder"          ` //
	Mutilvipname        string      `json:"mutil_vip_name"         orm:"MutilVipName"         ` //
	Sendaddid           int         `json:"send_add_id"            orm:"SendAddID"            ` //
	Sendemp             string      `json:"send_emp"               orm:"SendEmp"              ` //
	Thirdpayment        int         `json:"thirdpayment"           orm:"Thirdpayment"         ` //
	Thirdpaymentmoney   float64     `json:"third_payment_money"    orm:"ThirdPaymentMoney"    ` //
	Itembillno          string      `json:"item_bill_no"           orm:"ItemBillNo"           ` //
	Sumshippingmoney    float64     `json:"sum_shipping_money"     orm:"SumShippingMoney"     ` //
	Srunit              int         `json:"sr_unit"                orm:"SRUnit"               ` //
	SracountId          int         `json:"sr_acount_id"           orm:"SRAcount_ID"          ` //
	SracountMoney       float64     `json:"sr_acount_money"        orm:"SRAcount_Money"       ` //
	Srjsmoney           float64     `json:"srjs_money"             orm:"SRJSMoney"            ` //
	Zftype              int         `json:"zf_type"                orm:"ZFType"               ` //
	Billsendadd         string      `json:"bill_send_add"          orm:"BillSendAdd"          ` //
	WritejsbillDsYf     int         `json:"write_js_bill_ds_yf"    orm:"WriteJSBill_DS_YF"    ` //
	Chanjetpaylistid    int         `json:"chanjet_pay_list_id"    orm:"ChanjetPayListID"     ` //
	Mutilviplinktel     string      `json:"mutil_vip_linktel"      orm:"MutilVIPLinktel"      ` //
	Mutilvipmobiletel   string      `json:"mutil_vip_mobiletel"    orm:"MutilVIPMobiletel"    ` //
	Pdano               string      `json:"pda_no"                 orm:"PDANo"                ` //
	Inputyhmoney        float64     `json:"in_put_yh_money"        orm:"InPutYHMoney"         ` //
	Address             string      `json:"address"                orm:"ADDRESS"              ` //
	Sendman             string      `json:"send_man"               orm:"sendMan"              ` //
	Linkman             string      `json:"link_man"               orm:"LinkMan"              ` //
	Linktel             string      `json:"link_tel"               orm:"LinkTel"              ` //
	Mobiletel           string      `json:"mobile_tel"             orm:"MobileTel"            ` //
	Fax                 string      `json:"fax"                    orm:"fax"                  ` //
	Zipcode             string      `json:"zip_code"               orm:"zipCode"              ` //
	Cxrlmoney           float64     `json:"cx_rl_money"            orm:"cxRLMoney"            ` //
	Rllqmoney           float64     `json:"rllq_money"             orm:"RllqMoney"            ` //
	Unitayus            float64     `json:"unit_a_yu_s"            orm:"UnitAYuS"             ` //
	Unitayuf            float64     `json:"unit_a_yu_f"            orm:"UnitAYuF"             ` //
	InStoreid           int         `json:"in_store_id"            orm:"In_StoreID"           ` //
	OutStoreid          int         `json:"out_store_id"           orm:"Out_StoreID"          ` //
	Sendstate           int         `json:"send_state"             orm:"SendState"            ` //
	Sendsmsstate        int         `json:"send_sms_state"         orm:"SendSMSState"         ` //
	Userordersn         string      `json:"user_order_sn"          orm:"UserOrderSN"          ` //
	VipIntegralbase     float64     `json:"vip_integral_base"      orm:"VIP_IntegralBase"     ` //
	VipIntegralintegral float64     `json:"vip_integral_integral"  orm:"VIP_IntegralIntegral" ` //
	VipIntegralcardcode string      `json:"vip_integral_card_code" orm:"VIP_IntegralCardCode" ` //
	Jsstyle             int         `json:"js_style"               orm:"JSStyle"              ` //
	Mobileflag          int         `json:"mobile_flag"            orm:"mobileFlag"           ` //
	Orderno             string      `json:"order_no"               orm:"orderNo"              ` //
	Flagusecostprice    bool        `json:"flag_use_cost_price"    orm:"FlagUseCostPrice"     ` //
	Detailuserorder     string      `json:"detail_user_order"      orm:"DetailUserOrder"      ` //
	Multiple            float64     `json:"multiple"               orm:"multiple"             ` //
	Jinsuiinvoiceno     string      `json:"jin_sui_invoice_no"     orm:"JinSuiInvoiceNO"      ` //
	Coinpursemoney      float64     `json:"coin_purse_money"       orm:"CoinPurseMoney"       ` //
	Yanhstate           int         `json:"yan_hstate"             orm:"YanHstate"            ` //
	Mobilelistcout      int         `json:"mobile_list_cout"       orm:"MobileListCout"       ` //
	Mobileactcout       int         `json:"mobile_act_cout"        orm:"MobileActCout"        ` //
	Appimacmark         string      `json:"app_i_mac_mark"         orm:"AppIMacMark"          ` //
}
