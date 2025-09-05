package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"yl-system/internal/server"
)

func main() {
	ctx := gctx.New()

	// 创建服务器
	srv := server.NewServer(ctx)

	// 创建任务管理器
	taskManager := server.NewTaskManager(ctx, srv)

	// 启动任务管理器
	taskManager.Start()

	// 启动服务器
	go func() {
		if err := srv.Start(); err != nil {
			g.Log().Fatalf(ctx, "Server failed to start: %v", err)
		}
	}()

	// 等待中断信号
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	<-c

	g.Log().Info(ctx, "Shutting down server...")

	// 优雅关闭
	if err := srv.Stop(); err != nil {
		g.Log().Errorf(ctx, "Error shutting down server: %v", err)
	}

	g.Log().Info(ctx, "Server stopped")
}
