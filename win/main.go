package main

import (
	"context"
	"defu.com/tunnel/internal/cmd"
	"defu.com/tunnel/internal/logic/client"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/kardianos/service"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Program 结构体：实现 service.Interface 接口，定义服务的启动/停止逻辑
type Program struct {
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	installDir string
}

func (p *Program) Start(s service.Service) error {
	if p.installDir == "" {
		return fmt.Errorf("工作目录（service.dir）不能为空，请指定绝对路径")
	}
	if _, err := os.Stat(p.installDir); os.IsNotExist(err) {
		return fmt.Errorf("工作目录不存在：%s，请先创建", p.installDir)
	}
	g.Log().Info(p.ctx, p.installDir)
	if err := os.Chdir(p.installDir); err != nil {
		return fmt.Errorf("切换工作目录失败：%v", err)
	}

	p.ctx, p.cancel = context.WithCancel(p.ctx)

	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		cmd.Win.Run(p.ctx)
	}()
	g.Log().Info(context.Background(), "Windows 服务启动成功")
	return nil
}

func (p *Program) Stop(s service.Service) error {
	g.Log().Info(context.Background(), "开始停止 Windows 服务...")

	p.cancel()
	p.wg.Wait()

	g.Log().Info(context.Background(), "Windows 服务已停止")
	return nil
}

func main() {
	ctx := gctx.New()

	exePath, _ := os.Executable()
	serviceName := g.Cfg().MustGet(ctx, "server.service_name").String()
	if g.IsEmpty(serviceName) {
		g.Log().Fatal(ctx, "服务名称不能为空")
	}
	if err := g.Log().SetPath(filepath.Dir(exePath) + g.Cfg().MustGet(ctx, "logger.path").String()); err != nil {
		g.Log().Fatal(ctx, "设置日志路径失败: %v", err)
	}

	g.Log().Infof(ctx, "获取可执行文件路径: %v 工作目录: %s 服务名称: %s", exePath, filepath.Dir(exePath), serviceName)
	g.Log().Info(ctx, os.Args[1:])

	auth := client.GetAuth(ctx)
	if auth.StoreId == 0 || auth.CliId == 0 || auth.Ak == "" || auth.Sk == "" {
		g.Log().Fatal(ctx, "auth 配置错误: %+v", auth)
	}
	g.Log().Infof(ctx, "store_id: %d cli_id: %d ak: %s sk: %s", auth.StoreId, auth.CliId, auth.Ak, auth.Sk)

	// 1. 配置 Windows 服务参数
	svcConfig := &service.Config{
		Name:        serviceName,                                    // 服务名称（唯一标识，不能有空格）
		DisplayName: fmt.Sprintf("Df Client:%s Service", cmd.CliId), // 服务显示名称（在服务列表中可见）
		Description: "请求颖链，同步数据",                                    // 服务描述
	}

	// 2. 初始化程序实例
	prg := &Program{ctx: ctx, installDir: filepath.Dir(exePath)}
	// 3. 创建服务对象
	s, err := service.New(prg, svcConfig)
	if err != nil {
		g.Log().Fatal(ctx, "创建服务失败：", err)
	}

	// 处理命令行命令
	if len(os.Args) > 1 {
		cmd2 := strings.ToLower(os.Args[1])
		switch cmd2 {
		case "install":
			if err := s.Install(); err != nil {
				g.Log().Fatalf(ctx, "安装服务失败: %v", err)
			}
			g.Log().Info(ctx, "服务安装成功")

			return
		case "uninstall":
			if err := s.Uninstall(); err != nil {
				g.Log().Fatalf(ctx, "卸载服务失败: %v", err)
			}
			g.Log().Info(ctx, "服务卸载成功")
			return
		case "start":
			if err := s.Start(); err != nil {
				g.Log().Fatalf(ctx, "启动服务失败: %v", err)
			}
			g.Log().Info(ctx, "服务启动成功")
			return
		case "stop":
			if err := s.Stop(); err != nil {
				g.Log().Fatalf(ctx, "停止服务失败: %v", err)
			}
			g.Log().Info(ctx, "服务停止成功")
			return
		case "restart":
			if err := s.Restart(); err != nil {
				g.Log().Fatalf(ctx, "重启服务失败: %v", err)
			}
			g.Log().Info(ctx, "服务重启成功")
			return
		case "status":
			status, err := s.Status()
			if err != nil {
				g.Log().Fatalf(ctx, "获取服务状态失败: %v", err)
			}
			g.Log().Infof(ctx, "服务状态: %v", status)
			return
		}
	}

	// 如果没有指定命令，直接运行服务
	if err := s.Run(); err != nil {
		g.Log().Fatalf(ctx, "运行服务失败: %v", err)
	}
}
