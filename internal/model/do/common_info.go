// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Commoninfo is the golang structure of table CommonInfo for DAO operations like Where/Data.
type Commoninfo struct {
	g.Meta       `orm:"table:CommonInfo, do:true"`
	SId          interface{} //
	SSyb         interface{} //
	SClass       interface{} //
	UCode        interface{} //
	UName        interface{} //
	UAlias       interface{} //
	UFastcode    interface{} //
	URemark      interface{} //
	UDispindex   interface{} //
	FxtIsadd     interface{} //
	FxtCode      interface{} //
	Editdatetime *gtime.Time //
	SCheckedit   *gtime.Time //
}
