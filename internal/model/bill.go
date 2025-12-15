package model

type ModBillXSDdftMasterOutput struct {
	BillID int    `json:"BillID"`
	Re     int    `json:"Re"`
	Mess   string `json:"Mess"`
}
type ModBillXSDdftList1Output struct {
	Re   int    `json:"Re"`
	Mess string `json:"Mess"`
}
type BaseUnitRate struct {
	Ratio     float64 `json:"ratio"               orm:"Ratio"           `   //
	PdwNum    float64 `json:"pdw_num"             orm:"pDW_Num"           ` // 单位数量
	Costprice float64 `json:"cost_price"          orm:"CostPrice"         ` // 成本单价
	Costmoney float64 `json:"cost_money"          orm:"CostMoney"         ` // 成本金额
}
