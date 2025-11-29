package business

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/dao"
	"defu.com/tunnel/internal/model"
	"defu.com/tunnel/internal/model/do"
	"defu.com/tunnel/internal/model/entity"
	"defu.com/tunnel/internal/service"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sCallback struct {
}

func init() {
	service.RegisterCallback(NewCallback())
}

func NewCallback() *sCallback {
	return &sCallback{}
}

func (s *sCallback) HandleBusiness(ctx context.Context, req *model.BusinessRequest, storeId int) (*model.BusinessResponse, error) {
	out := &model.BusinessResponse{
		UUID:   req.UUID,
		Action: req.Action,
		Data:   req.Data,
	}
	errTx := dao.StoreTask.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var res *entity.StoreTask
		// 查询任务
		err := dao.StoreTask.Ctx(ctx).Where(dao.StoreTask.Columns().TaskId, req.UUID).Scan(&res)
		if err != nil {
			return err
		}
		if res != nil && res.Status == consts.TaskStatusProcessed {
			g.Log().Errorf(ctx, "[Callback] task %v has been processed, ignore", req.UUID)
			out.Status = res.Status
			out.Message = "task has been processed"
			return nil
		}
		if res == nil {
			task := do.StoreTask{
				TaskId:     req.UUID,
				StoreId:    storeId,
				TaskAction: req.Action,
				TaskData:   gconv.String(req.Data),
				Req:        gconv.String(req),
				ReqAt:      gtime.Now(),
				Status:     consts.TaskStatusPending,
			}
			// 插入任务
			_, err = dao.StoreTask.Ctx(ctx).Data(task).Insert()
			if err != nil {
				return err
			}
		}
		// todo 处理任务, 这里可以根据任务操作进行不同的处理
		out.Status = consts.TaskStatusProcessed
		out.Message = "task processed"
		// 更新任务响应数据
		data := &do.StoreTask{
			Resp:   gconv.String(out),
			RespAt: gtime.Now(),
			Status: out.Status,
		}
		_, err = dao.StoreTask.Ctx(ctx).Where(dao.StoreTask.Columns().TaskId, req.UUID).Data(data).Update()
		if err != nil {
			return err
		}
		return nil
	})
	if errTx != nil {
		return nil, errTx
	}
	return out, nil
}
func (s *sCallback) HandleBusinessResponse(ctx context.Context, req *model.BusinessResponse) error {
	errTx := dao.StoreTask.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var res *entity.StoreTask
		// 查询任务
		err := dao.StoreTask.Ctx(ctx).Where(dao.StoreTask.Columns().TaskId, req.UUID).Scan(&res)
		if err != nil {
			return err
		}
		if res == nil {
			return gerror.Newf("task not found, task_id: %v", req.UUID)
		}
		if res.Status == consts.TaskStatusProcessed {
			g.Log().Errorf(ctx, "[Callback] task %v has been processed, ignore", req.UUID)
			return nil
		}
		// 更新任务响应数据
		data := &do.StoreTask{
			Resp:   gconv.String(req),
			RespAt: gtime.Now(),
			Status: req.Status,
		}

		_, err = dao.StoreTask.Ctx(ctx).Where(dao.StoreTask.Columns().TaskId, req.UUID).Data(data).Update()
		if err != nil {
			return err
		}
		return nil
	})
	if errTx != nil {
		return errTx
	}
	return nil
}
