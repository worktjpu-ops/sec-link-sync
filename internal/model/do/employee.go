// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Employee is the golang structure of table Employee for DAO operations like Where/Data.
type Employee struct {
	g.Meta         `orm:"table:Employee, do:true"`
	SId            interface{} //
	SFullid        interface{} //
	SParentid      interface{} //
	SLayer         interface{} //
	SSoncount      interface{} //
	SSonall        interface{} //
	SSyb           interface{} //
	UCode          interface{} //
	UName          interface{} //
	UAlias         interface{} //
	UFastcode      interface{} //
	URemark        interface{} //
	DeptId         interface{} //
	Sex            interface{} //
	Birthday       interface{} //
	Idtcard        interface{} //
	Photo          interface{} //
	Photo1         interface{} //
	Education      interface{} //
	Linktel        interface{} //
	Mobiletel      interface{} //
	Email          interface{} //
	Address        interface{} //
	Postcode       interface{} //
	Indate         *gtime.Time //
	Duty           interface{} //
	Deduct         interface{} //
	Limithigh      interface{} //
	Limitlow       interface{} //
	BackupId       interface{} //
	BackupName     interface{} //
	Areceive0      interface{} //
	Apaydue0       interface{} //
	Uuno           interface{} //
	Editdatetime   *gtime.Time //
	Empstatus      interface{} //
	SCheckedit     *gtime.Time //
	Leavedate      interface{} //
	Leavingreasons interface{} //
}
