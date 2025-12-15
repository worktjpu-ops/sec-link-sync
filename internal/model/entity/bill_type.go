// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Billtype is the golang structure for table BillType.
type Billtype struct {
	SDispindex    int         `json:"s_disp_index"    orm:"s_DispIndex"   ` //
	SId           int         `json:"s_id"            orm:"s_ID"          ` //
	SFullid       string      `json:"s_full_id"       orm:"s_FullID"      ` //
	SParent       string      `json:"s_parent"        orm:"s_Parent"      ` //
	SSoncount     int         `json:"s_son_count"     orm:"s_SonCount"    ` //
	Billname      string      `json:"bill_name"       orm:"BillName"      ` //
	Billtype      int         `json:"bill_type"       orm:"BillType"      ` //
	Tabletype     int         `json:"table_type"      orm:"TableType"     ` //
	Inouttype     int         `json:"in_out_type"     orm:"InOutType"     ` //
	Sign1         string      `json:"sign_1"          orm:"Sign1"         ` //
	Sign2         string      `json:"sign_2"          orm:"Sign2"         ` //
	Sign3         string      `json:"sign_3"          orm:"Sign3"         ` //
	Sign4         string      `json:"sign_4"          orm:"Sign4"         ` //
	Sign5         string      `json:"sign_5"          orm:"Sign5"         ` //
	Sign6         string      `json:"sign_6"          orm:"Sign6"         ` //
	Sign7         string      `json:"sign_7"          orm:"Sign7"         ` //
	Sign8         string      `json:"sign_8"          orm:"Sign8"         ` //
	Sign9         string      `json:"sign_9"          orm:"Sign9"         ` //
	Sign10        string      `json:"sign_10"         orm:"Sign10"        ` //
	Vouchertypeid int         `json:"voucher_type_id" orm:"VoucherTypeID" ` //
	Rver          *gtime.Time `json:"r_ver"           orm:"rVer"          ` //
}
