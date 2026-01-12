package cmd

import (
	_ "defu.com/tunnel/utils/mssql"

	_ "defu.com/tunnel/internal/logic"

	"context"
	"defu.com/tunnel/internal/logic/client"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
)

// 服务配置
var (
	CliId       = ""
	Ak          = ""
	Sk          = ""
	ServiceName = ""
)
var (
	Win = gcmd.Command{
		Name:  "ylian",
		Usage: "ylian",
		Brief: "start ylian http server",

		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			g.Log().SetAsync(false)
			g.Log().Info(context.Background(), "ylian http server start")
			// 创建客户端
			cli := client.NewClient(ctx)

			cli.Run()
			return nil
		},
	}
)
