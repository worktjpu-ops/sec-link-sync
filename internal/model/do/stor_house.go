// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Storhouse is the golang structure of table StorHouse for DAO operations like Where/Data.
type Storhouse struct {
	g.Meta       `orm:"table:StorHouse, do:true"`
	SId          interface{} //
	SFullid      interface{} //
	SParentid    interface{} //
	SLayer       interface{} //
	SSoncount    interface{} //
	SSonall      interface{} //
	SSyb         interface{} //
	UCode        interface{} //
	UName        interface{} //
	UAlias       interface{} //
	UFastcode    interface{} //
	URemark      interface{} //
	Storclass    interface{} //
	BackupId     interface{} //
	Editdatetime *gtime.Time //
	SCheckedit   *gtime.Time //
}
