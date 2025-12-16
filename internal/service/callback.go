package service

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/model"
)

type (
	ICallback interface {
		HandleSrvReq(ctx context.Context, req *model.BusinessRequest, auth *model.Auth) (*model.BusinessResponse, error)
		HandleSrvResp(ctx context.Context, req *model.BusinessResponse) error
	}

	IStoreTask interface {
		DeleteExpiredTasks(ctx context.Context) error
	}

	// ISrvReqHandler 任务处理接口
	ISrvReqHandler interface {
		Handle(ctx context.Context, req *model.BusinessRequest, auth *model.Auth) (*model.BusinessResponse, error)
	}
	ISrvRespHandler interface {
		Handle(ctx context.Context, req *model.BusinessResponse) error
	}
	// ITaskDispatcher 任务调度接口
	ITaskDispatcher interface {
		RegisterSrvReqHandler(action consts.Action, handler ISrvReqHandler)
		DispatchSrvReq(ctx context.Context, req *model.BusinessRequest, auth *model.Auth) (*model.BusinessResponse, error)
		RegisterSrvRespHandler(action consts.Action, handler ISrvRespHandler)
		DispatchSrvResp(ctx context.Context, req *model.BusinessResponse) error
	}
)

var (
	localCallback       ICallback
	localTaskDispatcher ITaskDispatcher
	localStoreTask      IStoreTask
)

func Callback() ICallback {
	if localCallback == nil {
		panic("implement not found for interface ICallback, forgot register?")
	}
	return localCallback
}

func RegisterCallback(i ICallback) {
	localCallback = i
}
func TaskDispatcher() ITaskDispatcher {
	if localTaskDispatcher == nil {
		panic("implement not found for interface ITaskDispatcher, forgot register?")
	}
	return localTaskDispatcher
}

func RegisterTaskDispatcher(i ITaskDispatcher) {
	localTaskDispatcher = i
}

func StoreTask() IStoreTask {
	if localStoreTask == nil {
		panic("implement not found for interface IStoreTask, forgot register?")
	}
	return localStoreTask
}

func RegisterStoreTask(i IStoreTask) {
	localStoreTask = i
}
