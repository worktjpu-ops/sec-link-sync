// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Billsnday is the golang structure of table BillSNDay for DAO operations like Where/Data.
type Billsnday struct {
	g.Meta    `orm:"table:BillSNDay, do:true"`
	Counttype interface{} //
	Billtype  interface{} //
	Billdate  interface{} //
	Billcount interface{} //
	Macmark   interface{} //
	Rver      *gtime.Time //
}
