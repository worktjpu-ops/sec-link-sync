package handler

import (
	"context"
	"defu.com/tunnel/internal/model"
)

type SyncEmployeeHandler struct{}

func NewSyncEmployeeHandler() *SyncEmployeeHandler {
	return &SyncEmployeeHandler{}
}

func (t *SyncEmployeeHandler) Handle(ctx context.Context, req *model.BusinessRequest, storeId int) (*model.BusinessResponse, error) {
	//TODO implement me
	panic("implement me")
}
