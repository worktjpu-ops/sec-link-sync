// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Storhouse is the golang structure for table StorHouse.
type Storhouse struct {
	SId          int         `json:"s_id"           orm:"s_ID"         ` //
	SFullid      string      `json:"s_full_id"      orm:"s_FullID"     ` //
	SParentid    string      `json:"s_parent_id"    orm:"s_ParentID"   ` //
	SLayer       int         `json:"s_layer"        orm:"s_Layer"      ` //
	SSoncount    int         `json:"s_son_count"    orm:"s_SonCount"   ` //
	SSonall      int         `json:"s_son_all"      orm:"s_SonAll"     ` //
	SSyb         int         `json:"s_syb"          orm:"s_Syb"        ` //
	UCode        string      `json:"u_code"         orm:"u_Code"       ` //
	UName        string      `json:"u_name"         orm:"u_Name"       ` //
	UAlias       string      `json:"u_alias"        orm:"u_Alias"      ` //
	UFastcode    string      `json:"u_fast_code"    orm:"u_FastCode"   ` //
	URemark      string      `json:"u_remark"       orm:"u_Remark"     ` //
	Storclass    int         `json:"stor_class"     orm:"StorClass"    ` //
	BackupId     string      `json:"backup_id"      orm:"Backup_ID"    ` //
	Editdatetime *gtime.Time `json:"edit_date_time" orm:"EditDateTime" ` //
	SCheckedit   *gtime.Time `json:"s_check_edit"   orm:"s_checkEdit"  ` //
}
