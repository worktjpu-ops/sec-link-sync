package handler

import (
	"context"
	"defu.com/tunnel/internal/model"
)

type SyncStoreHouseHandler struct{}

func NewSyncStoreHouseHandler() *SyncStoreHouseHandler {
	return &SyncStoreHouseHandler{}
}

func (t *SyncStoreHouseHandler) Handle(ctx context.Context, req *model.BusinessRequest, storeId int) (*model.BusinessResponse, error) {
	//TODO implement me
	panic("implement me")
}
