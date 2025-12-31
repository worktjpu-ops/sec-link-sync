// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Users is the golang structure for table Users.
type Users struct {
	SId        int         `json:"s_id"         orm:"s_ID"        ` //
	SSyb       int         `json:"s_syb"        orm:"s_Syb"       ` //
	UCode      string      `json:"u_code"       orm:"u_Code"      ` //
	EmpId      int         `json:"emp_id"       orm:"Emp_ID"      ` //
	Password   string      `json:"password"     orm:"Password"    ` //
	Ime        string      `json:"ime"          orm:"Ime"         ` //
	SCheckedit *gtime.Time `json:"s_check_edit" orm:"s_checkEdit" ` //
}
