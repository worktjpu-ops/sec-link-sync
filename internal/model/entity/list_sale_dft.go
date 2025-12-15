// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Listsaledft is the golang structure for table ListSaleDft.
type Listsaledft struct {
	Autoid            int     `json:"auto_id"             orm:"AutoID"            ` //
	ListId            int     `json:"list_id"             orm:"List_ID"           ` // 单据唯一号
	BillId            int     `json:"bill_id"             orm:"Bill_ID"           ` // 单据主表ID
	StorId            int     `json:"stor_id"             orm:"Stor_ID"           ` // 仓库ID
	ProdId            int     `json:"prod_id"             orm:"Prod_ID"           ` // 商品ID
	ProdNumber        float64 `json:"prod_number"         orm:"Prod_Number"       ` // 商品数量
	ProdProddw        int     `json:"prod_prod_dw"        orm:"Prod_ProdDw"       ` // 商品单位
	ProdPrice         float64 `json:"prod_price"          orm:"Prod_Price"        ` // 商品单价
	ProdMoney         float64 `json:"prod_money"          orm:"Prod_Money"        ` // 商品金额
	Discount          float64 `json:"discount"            orm:"Discount"          ` // 折扣
	Disprice          float64 `json:"dis_price"           orm:"DisPrice"          ` // 折后单价
	Dismoney          float64 `json:"dis_money"           orm:"DisMoney"          ` // 折后金额
	Dismoney0         float64 `json:"dis_money_0"         orm:"DisMoney0"         ` // 折扣金额
	Tax               float64 `json:"tax"                 orm:"Tax"               ` // 税率
	Taxprice          float64 `json:"tax_price"           orm:"TaxPrice"          ` // 含税单价
	Taxmoney          float64 `json:"tax_money"           orm:"TaxMoney"          ` // 含税金额
	Taxmoney0         float64 `json:"tax_money_0"         orm:"TaxMoney0"         ` // 税额
	Remark            string  `json:"remark"              orm:"Remark"            ` // 备注
	Sernumber         string  `json:"ser_number"          orm:"SerNumber"         ` // 批号
	Outfactorydate    string  `json:"out_factory_date"    orm:"OutFactoryDate"    ` // 出厂日期
	DzyhDate          string  `json:"dzyh_date"           orm:"DZYH_Date"         ` // 打折优惠日期
	ProdOrder         int     `json:"prod_order"          orm:"Prod_Order"        ` // 商品序号
	PdwRatio          float64 `json:"pdw_ratio"           orm:"pDW_Ratio"         ` // 单位换算率
	PdwNum            float64 `json:"pdw_num"             orm:"pDW_Num"           ` // 单位数量
	Costprice         float64 `json:"cost_price"          orm:"CostPrice"         ` // 成本单价
	Costmoney         float64 `json:"cost_money"          orm:"CostMoney"         ` // 成本金额
	Inorout           int     `json:"inor_out"            orm:"InorOut"           ` // 入出库标识
	ProdDdid          int     `json:"prod_ddid"           orm:"Prod_DDID"         ` // 订单ID
	Tmpsyb            int     `json:"tmp_syb"             orm:"tmpSyb"            ` // 临时标志（信用额度），用于过账时客户端交互的回答
	Teamno            int     `json:"team_no"             orm:"TeamNo"            ` // 对账组号
	Dzsign            bool    `json:"dz_sign"             orm:"DZSign"            ` // 对账标识
	ZsSyb             bool    `json:"zs_syb"              orm:"ZS_Syb"            ` // 赠送标志
	Promotion         string  `json:"promotion"           orm:"Promotion"         ` // 特价
	Mutilcode         string  `json:"mutil_code"          orm:"MutilCode"         ` // 多编码
	RetailPrice       float64 `json:"retail_price"        orm:"Retail_Price"      ` // 零售价
	Diffmoney         float64 `json:"diff_money"          orm:"DiffMoney"         ` // 差异价
	Jsmoney           float64 `json:"js_money"            orm:"JSMoney"           ` // 结算金额
	Writejsbill       int     `json:"write_js_bill"       orm:"WriteJSBill"       ` // 前台录入价格标志：0 未录入 1 前台录入价格
	Zerosyb           int     `json:"zero_syb"            orm:"ZeroSyb"           ` // 可用会员卡标志
	Usevipsyb         int     `json:"use_vip_syb"         orm:"UseVIPSyb"         ` // 可用会员卡标志
	Dwratio           string  `json:"dw_ratio"            orm:"DWRatio"           ` // 单位换算率
	Prodquantity      string  `json:"prod_quantity"       orm:"ProdQuantity"      ` // 商品数量
	Dwratio1          string  `json:"dw_ratio_1"          orm:"DWRatio1"          ` // 单位换算率1
	Assistant1        string  `json:"assistant_1"         orm:"Assistant1"        ` // 辅数量1
	Dwratio2          string  `json:"dw_ratio_2"          orm:"DWRatio2"          ` // 单位换算率2
	Assistant2        string  `json:"assistant_2"         orm:"Assistant2"        ` // 辅数量2
	Addprod           bool    `json:"add_prod"            orm:"AddProd"           ` // 补订
	Remark1           string  `json:"remark_1"            orm:"Remark1"           ` // 备注1
	Remark2           string  `json:"remark_2"            orm:"Remark2"           ` // 备注2
	Remark3           string  `json:"remark_3"            orm:"Remark3"           ` // 备注3l
	Endfulllifedate   string  `json:"end_full_life_date"  orm:"EndFullLifeDate"   ` // 有效截止日期
	Bignum            float64 `json:"big_num"             orm:"BigNum"            ` // 大单位数量
	Midnum            float64 `json:"mid_num"             orm:"MidNum"            ` // 中单位数量
	Letnum            float64 `json:"let_num"             orm:"LetNum"            ` // 小单位数量
	Free1             int     `json:"free_1"              orm:"Free1"             ` // 自由项1
	Free2             int     `json:"free_2"              orm:"Free2"             ` // 自由项2
	Ifba              int     `json:"if_ba"               orm:"IfBA"              ` // 是否备案
	Arrivenumber      float64 `json:"arrive_number"       orm:"ArriveNumber"      ` // 出货数量
	ProdNumber2       float64 `json:"prod_number_2"       orm:"Prod_Number2"      ` // 商品第二数量
	ProdProddw2       int     `json:"prod_prod_dw_2"      orm:"Prod_ProdDw2"      ` // 商品第二数量单位
	PdwRatio2         float64 `json:"pdw_ratio_2"         orm:"pDW_Ratio2"        ` // 单位换算率2
	Groupid           int     `json:"groupid"             orm:"Groupid"           ` // 组号
	Lowmoney          float64 `json:"low_money"           orm:"LowMoney"          ` // 最低金额
	Upintegral        float64 `json:"up_integral"         orm:"UpIntegral"        ` // 上限积分
	Integralall       float64 `json:"integral_all"        orm:"IntegralAll"       ` // 累积积分
	Baseintegralmoney float64 `json:"base_integral_money" orm:"BaseIntegralMoney" ` // 基本积分金额
	Baseintegral      float64 `json:"base_integral"       orm:"BaseIntegral"      ` // 基本积分
	ProdBasenumber    float64 `json:"prod_base_number"    orm:"Prod_BaseNumber"   ` // 基本数量
	Thnumber1         float64 `json:"th_number_1"         orm:"THNumber_1"        ` // 退货数量
	MdlistId          int     `json:"md_list_id"          orm:"MDList_ID"         ` // 门店唯一号
	Arrivemoney       float64 `json:"arrive_money"        orm:"ArriveMoney"       ` // 出货金额
	ProdDdbillid      int     `json:"prod_dd_bill_id"     orm:"Prod_DDBillID"     ` // 订单单据ID
	BjdDdid           int     `json:"bjd_ddid"            orm:"BJD_DDID"          ` //
	Advsyb            int     `json:"adv_syb"             orm:"AdvSyb"            ` //
	AdvId             int     `json:"adv_id"              orm:"ADV_ID"            ` //
	Canintegralmoney  float64 `json:"can_integral_money"  orm:"CanIntegralMoney"  ` //
	Integraltimes     float64 `json:"integral_times"      orm:"IntegralTimes"     ` //
	Property          string  `json:"property"            orm:"Property"          ` //
	RBillsn           string  `json:"r_bill_sn"           orm:"R_BillSN"          ` //
	Userordersn       string  `json:"user_order_sn"       orm:"UserOrderSN"       ` //
	Jsnumber          float64 `json:"js_number"           orm:"JSNumber"          ` //
	Remark4           float64 `json:"remark_4"            orm:"Remark4"           ` //
	Remark5           float64 `json:"remark_5"            orm:"Remark5"           ` //
	Unitlogprice      float64 `json:"unit_log_price"      orm:"UnitLogPrice"      ` //
	Checkqty          float64 `json:"check_qty"           orm:"CheckQty"          ` //
}
