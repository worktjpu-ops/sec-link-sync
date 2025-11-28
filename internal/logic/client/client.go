package client

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"net"
	"sync"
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
