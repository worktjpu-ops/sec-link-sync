package handler

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/dao"
	"defu.com/tunnel/internal/model"
	"github.com/gogf/gf/v2/container/gvar"
)

type SyncUnitsHandler struct{}

func NewSyncUnitsHandler() *SyncUnitsHandler {
	return &SyncUnitsHandler{}
}

func (t *SyncUnitsHandler) Handle(ctx context.Context, req *model.BusinessRequest, storeId int) (*model.BusinessResponse, error) {
	resp := &model.BusinessResponse{
		UUID:   req.UUID,
		Action: req.Action,
		Status: consts.TaskStatusProcessed,
	}
	taskData := model.SyncTaskData{}
	err := gvar.New(req.Data).Scan(&taskData)
	if err != nil {
		resp.Status = consts.TaskStatusFailed
		resp.Message = err.Error()
		return nil, err
	}
	if taskData.SyncMode == consts.SyncModeFull {
		list := make([]*model.Units, 0)
		err := dao.Units.Ctx(ctx).Scan(&list)
		if err != nil {
			resp.Status = consts.TaskStatusFailed
			resp.Message = err.Error()
			return resp, err
		}
		resp.Data = list
	}
	// 增量同步
	if taskData.SyncMode == consts.SyncModeInc {

	}
	return resp, nil
}
