package business

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/logic/business/srv_req"
	"defu.com/tunnel/internal/model"
	"defu.com/tunnel/internal/service"
	"github.com/gogf/gf/v2/errors/gerror"
)

type sTaskDispatcher struct {
	mp  map[consts.Action]service.ISrvReqHandler
	mp2 map[consts.Action]service.ISrvRespHandler
}

func init() {
	service.RegisterTaskDispatcher(NewTaskDispatcher())
	service.TaskDispatcher().RegisterSrvReqHandler(consts.ActionSyncEmployee, srv_req.NewSyncEmployeeHandler())
	service.TaskDispatcher().RegisterSrvReqHandler(consts.ActionSyncCustomer, srv_req.NewSyncCustomerHandler())
	service.TaskDispatcher().RegisterSrvReqHandler(consts.ActionSyncProduct, srv_req.NewSyncProductHandler())
	service.TaskDispatcher().RegisterSrvReqHandler(consts.ActionSyncWareHouse, srv_req.NewSyncWarehouseHandler())
	service.TaskDispatcher().RegisterSrvReqHandler(consts.ActionCreateXsdDft, srv_req.NewCreateXsdDftHandler())
}

func NewTaskDispatcher() *sTaskDispatcher {
	return &sTaskDispatcher{
		mp:  make(map[consts.Action]service.ISrvReqHandler),
		mp2: make(map[consts.Action]service.ISrvRespHandler),
	}
}

func (s *sTaskDispatcher) RegisterSrvReqHandler(action consts.Action, handler service.ISrvReqHandler) {
	s.mp[action] = handler
}

func (s *sTaskDispatcher) DispatchSrvReq(ctx context.Context, req *model.BusinessRequest, auth *model.Auth) (*model.BusinessResponse, error) {
	handler, ok := s.mp[req.Action]
	if !ok {
		return nil, gerror.New("action not supported")
	}
	return handler.Handle(ctx, req, auth)
}
func (s *sTaskDispatcher) RegisterSrvRespHandler(action consts.Action, handler service.ISrvRespHandler) {
	s.mp2[action] = handler
}

func (s *sTaskDispatcher) DispatchSrvResp(ctx context.Context, req *model.BusinessResponse) error {
	handler, ok := s.mp2[req.Action]
	if !ok {
		return gerror.New("action not supported")
	}
	return handler.Handle(ctx, req)
}
