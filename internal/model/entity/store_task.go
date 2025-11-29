// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"defu.com/tunnel/internal/consts"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreTask is the golang structure for table store_task.
type StoreTask struct {
	Id         int               `json:"id"          orm:"id"          ` //
	TaskId     string            `json:"task_id"     orm:"task_id"     ` //
	StoreId    int               `json:"store_id"    orm:"store_id"    ` //
	TaskAction int               `json:"task_action" orm:"task_action" ` //
	TaskData   string            `json:"task_data"   orm:"task_data"   ` //
	Req        string            `json:"req"         orm:"req"         ` //
	ReqAt      *gtime.Time       `json:"req_at"      orm:"req_at"      ` //
	Resp       string            `json:"resp"        orm:"resp"        ` //
	RespAt     *gtime.Time       `json:"resp_at"     orm:"resp_at"     ` //
	Status     consts.TaskStatus `json:"status"      orm:"status"      ` //
	CreatedAt  *gtime.Time       `json:"created_at"  orm:"created_at"  ` //
	UpdatedAt  *gtime.Time       `json:"updated_at"  orm:"updated_at"  ` //
}
