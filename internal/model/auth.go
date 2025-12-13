package model

import "defu.com/tunnel/internal/consts"

type Auth struct {
	StoreId int    `json:"store_id"`
	Ak      string `json:"ak"`
	Sk      string `json:"sk"`
}

type SyncTaskData struct {
	SyncMode consts.SyncMode `json:"sync_mode"`
	Version  int             `json:"version"`
}
