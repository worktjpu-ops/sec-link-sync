// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Billsnday is the golang structure for table BillSNDay.
type Billsnday struct {
	Counttype int         `json:"count_type" orm:"CountType" ` //
	Billtype  int         `json:"bill_type"  orm:"BillType"  ` //
	Billdate  string      `json:"bill_date"  orm:"BillDate"  ` //
	Billcount int         `json:"bill_count" orm:"BillCount" ` //
	Macmark   string      `json:"mac_mark"   orm:"MacMark"   ` //
	Rver      *gtime.Time `json:"r_ver"      orm:"rVer"      ` //
}
