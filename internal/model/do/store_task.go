// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreTask is the golang structure of table df_store_task for DAO operations like Where/Data.
type StoreTask struct {
	g.Meta     `orm:"table:df_store_task, do:true"`
	Id         interface{} //
	TaskId     interface{} //
	StoreId    interface{} //
	CliId      interface{} //
	TaskAction interface{} //
	TaskData   interface{} //
	Req        interface{} //
	ReqAt      *gtime.Time //
	Resp       interface{} //
	RespAt     *gtime.Time //
	Status     interface{} //
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
}
