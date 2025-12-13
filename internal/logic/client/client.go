package client

import (
	"context"
	"defu.com/tunnel/internal/service"
	"github.com/gogf/gf/v2/frame/g"
	"net"
	"sync"
	"time"
)

// Client TCP客户端
type Client struct {
	ctx      context.Context
	stopChan chan struct{}
	wg       sync.WaitGroup
}

// NewClient 创建新的客户端
func NewClient(ctx context.Context) *Client {
	return &Client{
		ctx: ctx,
		wg:  sync.WaitGroup{},
	}
}

// Stop 停止客户端
func (c *Client) Stop() error {
	close(c.stopChan)
	c.wg.Wait()

	return nil
}

// Run 启动客户端
func (c *Client) Run() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		c.delTasks()
	}()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.stopChan:
			return
		default:
			c.reconnect()
		}
	}
}

// reconnect 重新连接
func (c *Client) reconnect() {
	addr := g.Cfg().MustGet(c.ctx, "server.address").String()
	g.Log().Infof(c.ctx, "[Client] Connecting to server: %s", addr)

	// 连接到服务器
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		g.Log().Errorf(c.ctx, "[Client] Failed to connect to server: %v", err)
		return
	}
	// 创建新的连接
	ylConn := NewYLConn(c.ctx, conn)
	defer func() {
		ylConn.Stop()
		g.Log().Infof(c.ctx, "[Client] Connection closed")
	}()
	// 启动连接
	if err := ylConn.Start(); err != nil {
		g.Log().Errorf(c.ctx, "[Client] Failed to start connection: %v", err)
		return
	}

	select {
	case <-c.ctx.Done():
		return
	case <-ylConn.Done():
		return
	}
}

func (c *Client) delTasks() {
	interval := g.Cfg().MustGet(c.ctx, "task.interval", 30).Int64() * 10
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	err := service.StoreTask().DeleteExpiredTasks(c.ctx)
	if err != nil {
		g.Log().Errorf(c.ctx, "[Client] Failed to delete expired tasks: %v", err)
	}

	for {
		select {
		case <-c.stopChan:
			return
		case <-c.ctx.Done():
			return
		case <-ticker.C:

			err := service.StoreTask().DeleteExpiredTasks(c.ctx)
			if err != nil {
				g.Log().Errorf(c.ctx, "[Client] Failed to delete expired tasks: %v", err)
				continue
			}
		}
	}
}
