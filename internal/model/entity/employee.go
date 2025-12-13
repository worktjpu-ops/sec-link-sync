// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Employee is the golang structure for table Employee.
type Employee struct {
	SId            int         `json:"s_id"            orm:"s_ID"           ` //
	SFullid        string      `json:"s_full_id"       orm:"s_FullID"       ` //
	SParentid      string      `json:"s_parent_id"     orm:"s_ParentID"     ` //
	SLayer         int         `json:"s_layer"         orm:"s_Layer"        ` //
	SSoncount      int         `json:"s_son_count"     orm:"s_SonCount"     ` //
	SSonall        int         `json:"s_son_all"       orm:"s_SonAll"       ` //
	SSyb           int         `json:"s_syb"           orm:"s_Syb"          ` //
	UCode          string      `json:"u_code"          orm:"u_Code"         ` //
	UName          string      `json:"u_name"          orm:"u_Name"         ` //
	UAlias         string      `json:"u_alias"         orm:"u_Alias"        ` //
	UFastcode      string      `json:"u_fast_code"     orm:"u_FastCode"     ` //
	URemark        string      `json:"u_remark"        orm:"u_Remark"       ` //
	DeptId         int         `json:"dept_id"         orm:"Dept_ID"        ` //
	Sex            string      `json:"sex"             orm:"Sex"            ` //
	Birthday       string      `json:"birthday"        orm:"Birthday"       ` //
	Idtcard        string      `json:"idt_card"        orm:"IDTCard"        ` //
	Photo          string      `json:"photo"           orm:"Photo"          ` //
	Photo1         string      `json:"photo_1"         orm:"Photo1"         ` //
	Education      string      `json:"education"       orm:"Education"      ` //
	Linktel        string      `json:"link_tel"        orm:"LinkTel"        ` //
	Mobiletel      string      `json:"mobile_tel"      orm:"MobileTel"      ` //
	Email          string      `json:"e_mail"          orm:"EMail"          ` //
	Address        string      `json:"address"         orm:"Address"        ` //
	Postcode       string      `json:"postcode"        orm:"Postcode"       ` //
	Indate         *gtime.Time `json:"in_date"         orm:"InDate"         ` //
	Duty           string      `json:"duty"            orm:"Duty"           ` //
	Deduct         float64     `json:"deduct"          orm:"Deduct"         ` //
	Limithigh      float64     `json:"limit_high"      orm:"LimitHigh"      ` //
	Limitlow       float64     `json:"limit_low"       orm:"LimitLow"       ` //
	BackupId       string      `json:"backup_id"       orm:"Backup_ID"      ` //
	BackupName     string      `json:"backup_name"     orm:"Backup_Name"    ` //
	Areceive0      float64     `json:"a_receive_0"     orm:"AReceive_0"     ` //
	Apaydue0       float64     `json:"a_pay_due_0"     orm:"APayDue_0"      ` //
	Uuno           string      `json:"uu_no"           orm:"UUNo"           ` //
	Editdatetime   *gtime.Time `json:"edit_date_time"  orm:"EditDateTime"   ` //
	Empstatus      int         `json:"emp_status"      orm:"EmpStatus"      ` //
	SCheckedit     *gtime.Time `json:"s_check_edit"    orm:"s_checkEdit"    ` //
	Leavedate      string      `json:"leave_date"      orm:"LeaveDate"      ` //
	Leavingreasons string      `json:"leaving_reasons" orm:"LeavingReasons" ` //
}
