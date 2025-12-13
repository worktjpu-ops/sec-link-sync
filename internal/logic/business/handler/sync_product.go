package handler

import (
	"context"
	"defu.com/tunnel/internal/model"
)

type SyncProductHandler struct{}

func NewSyncProductHandler() *SyncProductHandler {
	return &SyncProductHandler{}
}

func (t *SyncProductHandler) Handle(ctx context.Context, req *model.BusinessRequest, storeId int) (*model.BusinessResponse, error) {
	//TODO implement me
	panic("implement me")
}
