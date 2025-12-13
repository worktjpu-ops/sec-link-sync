package business

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/logic/business/handler"
	"defu.com/tunnel/internal/model"
	"defu.com/tunnel/internal/service"
	"github.com/gogf/gf/v2/errors/gerror"
)

type sTaskDispatcher struct {
	mp map[consts.Action]service.ITaskHandler
}

func init() {
	service.RegisterTaskDispatcher(NewTaskDispatcher())
	service.TaskDispatcher().Register(consts.ActionSyncEmployee, handler.NewSyncEmployeeHandler())
	service.TaskDispatcher().Register(consts.ActionSyncUnits, handler.NewSyncUnitsHandler())
	service.TaskDispatcher().Register(consts.ActionSyncProduct, handler.NewSyncProductHandler())
	service.TaskDispatcher().Register(consts.ActionSyncStoreHouse, handler.NewSyncStoreHouseHandler())
}

func NewTaskDispatcher() *sTaskDispatcher {
	return &sTaskDispatcher{
		mp: make(map[consts.Action]service.ITaskHandler),
	}
}

func (s *sTaskDispatcher) Register(action consts.Action, handler service.ITaskHandler) {
	s.mp[action] = handler
}

func (s *sTaskDispatcher) Dispatch(ctx context.Context, req *model.BusinessRequest, storeId int) (*model.BusinessResponse, error) {
	handler, ok := s.mp[req.Action]
	if !ok {
		return nil, gerror.New("action not supported")
	}
	return handler.Handle(ctx, req, storeId)
}
