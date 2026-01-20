package model

import "defu.com/tunnel/internal/consts"

// SyncTaskData 同步任务数据
type SyncTaskData struct {
	SyncMode consts.SyncMode `json:"sync_mode"`
	Version  int             `json:"version"`
}

// CreateXsdDftTaskData 创建xsd草稿任务数据
type CreateXsdDftTaskData struct {
	GUID     string            `json:"guid"`      // 单据GUID
	BillDate string            `json:"bill_date"` // 单据日期
	BillTime string            `json:"bill_time"` // 单据时间
	BillSN   string            `json:"bill_sn"`   // 单据编号
	UnitID   int               `json:"unit_id"`   // 来往单位
	EmpID    int               `json:"emp_id"`    // 经办人
	StoreID  int               `json:"store_id"`  // 出库仓库
	Abst     string            `json:"abst"`      // 摘要
	OrderID  string            `json:"order_id"`  // 订单ID
	BillID   string            `json:"bill_id"`   // 出库单
	Remark   string            `json:"remark"`
	Items    []*XsdDftSaleItem `json:"items"` // 商品列表
}
type XsdDftSaleItem struct {
	ProdID     int     `json:"prod_id"`     // 商品ID
	ProdDw     int     `json:"prod_dw"`     // 商品单位
	ProdNumber float64 `json:"prod_number"` // 商品数量
	ProdPrice  float64 `json:"prod_price"`  // 商品单价
	ProdMoney  float64 `json:"prod_money"`  // 商品金额
}
