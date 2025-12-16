// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"defu.com/tunnel/internal/consts"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreTask is the golang structure for table store_task.
type StoreTask struct {
	Id         int               `json:"id"          orm:"id"          ` //
	TaskId     string            `json:"task_id"     orm:"task_id"     ` //
	StoreId    int               `json:"store_id"    orm:"store_id"    ` //
	CliId      int               `json:"cli_id"      orm:"cli_id"      ` //
	TaskAction consts.Action     `json:"task_action" orm:"task_action" ` // 任务操作
	TaskData   *gjson.Json       `json:"task_data"   orm:"task_data"   ` // 任务数据
	Req        *gjson.Json       `json:"req"         orm:"req"         ` // 请求数据
	ReqAt      *gtime.Time       `json:"req_at"      orm:"req_at"      ` // 请求时间
	Resp       *gjson.Json       `json:"resp"        orm:"resp"        ` // 响应数据
	RespAt     *gtime.Time       `json:"resp_at"     orm:"resp_at"     ` // 响应时间
	Status     consts.TaskStatus `json:"status"      orm:"status"      ` // 任务状态(0:待处理,10:处理中,20:已处理,30:处理失败)
	CreatedAt  *gtime.Time       `json:"created_at"  orm:"created_at"  ` //
	UpdatedAt  *gtime.Time       `json:"updated_at"  orm:"updated_at"  ` //
}
