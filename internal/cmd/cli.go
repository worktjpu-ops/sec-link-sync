package cmd

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/logic/client"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gproc"
	"os"
	"sync"
	"time"
)

var (
	Main = gcmd.Command{
		Name:  "ylian",
		Usage: "ylian",
		Brief: "start ylian http server",

		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			g.Log().SetAsync(false)

			cancelCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			wg := sync.WaitGroup{}

			// 创建客户端
			cli := client.NewClient(ctx)

			// 启动客户端
			if err := cli.Start(); err != nil {
				g.Log().Fatalf(ctx, "Client failed to start: %v", err)
			}

			// 启动后发送测试业务消息
			go func() {
				time.Sleep(2 * time.Second)
				if err := cli.SendBusinessMessage(consts.ActionTest, map[string]interface{}{
					"test": "data",
				}); err != nil {
					g.Log().Errorf(ctx, "Failed to send business message: %v", err)
				}
			}()

			gproc.AddSigHandlerShutdown(func(sig os.Signal) {
				g.Log().Infof(cancelCtx, "Received signal: %s", sig)
				cancel()
				// 优雅关闭
				if err := cli.Stop(); err != nil {
					g.Log().Errorf(ctx, "Error shutting down server: %v", err)
				}
				// 等待服务器关闭
				wg.Wait()
			})
			gproc.Listen()
			return nil
		},
	}
)
