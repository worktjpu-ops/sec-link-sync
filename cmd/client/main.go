package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"yl-system/internal/client"
)

func main() {
	ctx := gctx.New()

	// 创建客户端
	cli := client.NewClient(ctx)

	// 启动客户端
	if err := cli.Start(); err != nil {
		g.Log().Fatalf(ctx, "Client failed to start: %v", err)
	}

	// 启动后发送测试业务消息
	go func() {
		time.Sleep(2 * time.Second)
		if err := cli.SendBusinessMessage("test_action", map[string]interface{}{
			"test": "data",
		}); err != nil {
			g.Log().Errorf(ctx, "Failed to send business message: %v", err)
		}
	}()

	// 等待中断信号
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	<-c

	g.Log().Info(ctx, "Shutting down client...")

	// 优雅关闭
	if err := cli.Stop(); err != nil {
		g.Log().Errorf(ctx, "Error shutting down client: %v", err)
	}

	g.Log().Info(ctx, "Client stopped")
}
