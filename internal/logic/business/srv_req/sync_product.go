package srv_req

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/dao"
	"defu.com/tunnel/internal/model"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type SyncProductHandler struct{}

func NewSyncProductHandler() *SyncProductHandler {
	return &SyncProductHandler{}
}

func (t *SyncProductHandler) Handle(ctx context.Context, req *model.BusinessRequest, auth *model.Auth) (*model.BusinessResponse, error) {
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

	list := make([]*model.Product, 0)
	err = dao.Product.Ctx(ctx).WhereNot(dao.Product.Columns().SSyb, -1).Scan(&list)
	if err != nil {
		resp.Message = err.Error()
		return resp, err
	}
	err = g.Model("a_vw_ProdDwPrice").Ctx(ctx).Safe().
		Where("s_ID", gdb.ListItemValuesUnique(list, "SId")).
		Fields("s_ID,ProdDW,Ratio,ProddwName,SerialNum").
		ScanList(&list, "Units", "SId:SId")

	resp.Data = list
	resp.Status = consts.TaskStatusProcessed
	resp.Message = "success"
	return resp, nil
}
