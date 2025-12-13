package auth

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/dao"
	"defu.com/tunnel/internal/service"
	"github.com/gogf/gf/v2/os/gtime"
)

type sStoreTask struct {
}

func init() {
	service.RegisterStoreTask(NewStoreTask())
}

func NewStoreTask() *sStoreTask {
	return &sStoreTask{}
}

func (s *sStoreTask) DeleteExpiredTasks(ctx context.Context) error {
	type tmp struct {
		StoreId    int
		TaskAction consts.Action
		Max        *gtime.Time
		Min        *gtime.Time
		Num        int64
	}
	stats := make([]*tmp, 0)
	err := dao.StoreTask.Ctx(ctx).
		Where(dao.StoreTask.Columns().Status, consts.TaskStatusProcessed).
		Group(dao.StoreTask.Columns().StoreId, dao.StoreTask.Columns().TaskAction).
		Fields(dao.StoreTask.Columns().StoreId, dao.StoreTask.Columns().TaskAction, "max(created_at) as max, min(created_at) as min, sum(1) as num").
		Scan(&stats)
	if err != nil {
		return err
	}
	// 删除过期任务
	for _, item := range stats {
		if item.Num > 10 {
			deleteAt := item.Max.Unix() - ((item.Max.Unix()-item.Min.Unix())/item.Num)*10
			if deleteAt >= item.Max.Unix() {
				deleteAt = item.Max.Unix() - 1
			}
			_, err = dao.StoreTask.Ctx(ctx).
				Where(dao.StoreTask.Columns().Status, consts.TaskStatusProcessed).
				Where(dao.StoreTask.Columns().StoreId, item.StoreId).
				Where(dao.StoreTask.Columns().TaskAction, item.TaskAction).
				WhereLT(dao.StoreTask.Columns().CreatedAt, gtime.New(deleteAt)).
				Delete()
			if err != nil {
				return err
			}
		}
	}
	return err
}
