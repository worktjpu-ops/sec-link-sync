// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Commoninfo is the golang structure for table CommonInfo.
type Commoninfo struct {
	SId          int         `json:"s_id"           orm:"s_ID"         ` //
	SSyb         int         `json:"s_syb"          orm:"s_Syb"        ` //
	SClass       int         `json:"s_class"        orm:"s_Class"      ` //
	UCode        string      `json:"u_code"         orm:"u_Code"       ` //
	UName        string      `json:"u_name"         orm:"u_Name"       ` //
	UAlias       string      `json:"u_alias"        orm:"u_Alias"      ` //
	UFastcode    string      `json:"u_fast_code"    orm:"u_FastCode"   ` //
	URemark      string      `json:"u_remark"       orm:"u_Remark"     ` //
	UDispindex   int         `json:"u_disp_index"   orm:"u_DispIndex"  ` //
	FxtIsadd     int         `json:"fxt_is_add"     orm:"Fxt_isAdd"    ` //
	FxtCode      string      `json:"fxt_code"       orm:"Fxt_code"     ` //
	Editdatetime *gtime.Time `json:"edit_date_time" orm:"EditDateTime" ` //
	SCheckedit   *gtime.Time `json:"s_check_edit"   orm:"s_checkEdit"  ` //
}
