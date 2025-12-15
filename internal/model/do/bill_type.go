// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Billtype is the golang structure of table BillType for DAO operations like Where/Data.
type Billtype struct {
	g.Meta        `orm:"table:BillType, do:true"`
	SDispindex    interface{} //
	SId           interface{} //
	SFullid       interface{} //
	SParent       interface{} //
	SSoncount     interface{} //
	Billname      interface{} //
	Billtype      interface{} //
	Tabletype     interface{} //
	Inouttype     interface{} //
	Sign1         interface{} //
	Sign2         interface{} //
	Sign3         interface{} //
	Sign4         interface{} //
	Sign5         interface{} //
	Sign6         interface{} //
	Sign7         interface{} //
	Sign8         interface{} //
	Sign9         interface{} //
	Sign10        interface{} //
	Vouchertypeid interface{} //
	Rver          *gtime.Time //
}
