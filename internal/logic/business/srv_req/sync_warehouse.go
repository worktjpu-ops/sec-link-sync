package srv_req

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/dao"
	"defu.com/tunnel/internal/model"
	"github.com/gogf/gf/v2/container/gvar"
)

type SyncWarehouseHandler struct{}

func NewSyncWarehouseHandler() *SyncWarehouseHandler {
	return &SyncWarehouseHandler{}
}

func (t *SyncWarehouseHandler) Handle(ctx context.Context, req *model.BusinessRequest, auth *model.Auth) (*model.BusinessResponse, error) {
	resp := &model.BusinessResponse{
		UUID:   req.UUID,
		Action: req.Action,
		Status: consts.TaskStatusFailed,
	}
	taskData := model.SyncTaskData{}
	err := gvar.New(req.Data).Scan(&taskData)
	if err != nil {
		resp.Message = err.Error()
		return nil, err
	}

	list := make([]*model.Warehouse, 0)
	err = dao.Storhouse.Ctx(ctx).Scan(&list)
	if err != nil {
		resp.Message = err.Error()
		return resp, err
	}
	resp.Data = list

	resp.Status = consts.TaskStatusProcessed
	resp.Message = "success"
	return resp, nil
}
