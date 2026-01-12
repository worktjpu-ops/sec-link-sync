package client

import (
	"context"
	"defu.com/tunnel/internal/model"
	"github.com/gogf/gf/v2/frame/g"
)

func GetAuth(ctx context.Context) *model.Auth {
	return &model.Auth{
		StoreId: g.Cfg().MustGet(ctx, "server.auth.store_id").Int(),
		CliId:   g.Cfg().MustGet(ctx, "server.auth.cli_id").Int(),
		Ak:      g.Cfg().MustGet(ctx, "server.auth.ak").String(),
		Sk:      g.Cfg().MustGet(ctx, "server.auth.sk").String(),
	}
}
