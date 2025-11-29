package service

import (
	"context"
	"defu.com/tunnel/internal/model"
)

type (
	ICallback interface {
		HandleBusiness(ctx context.Context, req *model.BusinessRequest, storeId int) (*model.BusinessResponse, error)
		HandleBusinessResponse(ctx context.Context, req *model.BusinessResponse) error
	}
)

var (
	localCallback ICallback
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
