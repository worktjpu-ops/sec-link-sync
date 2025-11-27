package client

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"net"
	"time"

	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/logic/protocol"
	"defu.com/tunnel/internal/model"
	"defu.com/tunnel/utils/crypto"
)

// Client TCP客户端
type Client struct {
	ctx      context.Context
	conn     net.Conn
	signer   crypto.Signer
	handler  *protocol.ClientHandler
	stopChan chan struct{}

	heartbeatInterval int64
	heartbeatTimeout  int64
	ak                string
	sk                string
	storeId           string
}

// NewClient 创建新的客户端
func NewClient(ctx context.Context) *Client {

	interval := g.Cfg().MustGet(ctx, "server.heartbeat.interval").Int64()
	timeout := g.Cfg().MustGet(ctx, "server.heartbeat.timeout").Int64()
	signer := crypto.NewHMACSigner()
	handler := protocol.NewHandler(ctx, signer)

	return &Client{
		ctx:               ctx,
		signer:            signer,
		handler:           handler,
		stopChan:          make(chan struct{}),
		heartbeatInterval: interval,
		heartbeatTimeout:  timeout,
		ak:                g.Cfg().MustGet(ctx, "server.auth.ak").String(),
		sk:                g.Cfg().MustGet(ctx, "server.auth.sk").String(),
		storeId:           g.Cfg().MustGet(ctx, "server.auth.store_id").String(),
	}
}

// Start 启动客户端
func (c *Client) Start() error {
	addr := g.Cfg().MustGet(c.ctx, "server.address").String()
	g.Log().Infof(c.ctx, "[Start] Connecting to server: %s", addr)

	// 连接到服务器
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return gerror.Wrap(err, "failed to connect to server")
	}

	c.conn = conn

	// 发送认证消息
	if err := c.authenticate(); err != nil {
		defer func() {
			if err := conn.Close(); err != nil {
				g.Log().Errorf(c.ctx, "[Start] Failed to close connection: %v", err)
			}
		}()
		return gerror.Wrap(err, "failed to authenticate")
	}

	// 启动心跳goroutine
	go c.startHeartbeat()

	// 启动消息处理goroutine
	go c.handleMessages()

	return nil
}

// Stop 停止客户端
func (c *Client) Stop() error {
	close(c.stopChan)

	if c.conn != nil {
		return c.conn.Close()
	}

	return nil
}

// authenticate 发送认证消息
func (c *Client) authenticate() error {
	authReq := model.AuthRequest{
		StoreID: c.storeId, // 应该从配置获取
	}

	return c.handler.SendMessage(c.conn, consts.AuthType, authReq)
}

// reconnect 重新连接
func (c *Client) reconnect() {
	g.Log().Infof(c.ctx, "[reconnect] Attempting to reconnect...")

	// 关闭当前连接
	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			g.Log().Errorf(c.ctx, "[reconnect] Failed to close connection: %v", err)
		}
	}

	// 重试连接
	for {
		select {
		case <-c.stopChan:
			return
		default:
			if err := c.Start(); err != nil {
				g.Log().Errorf(c.ctx, "[reconnect] Reconnection failed: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}
			return
		}
	}
}

// startHeartbeat 启动心跳
func (c *Client) startHeartbeat() {
	ticker := time.NewTicker(time.Duration(c.heartbeatInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.stopChan:
			return
		case <-ticker.C:
			heartbeat := model.Heartbeat{
				Status: consts.HeartStatusOk,
			}

			if err := c.handler.SendMessage(c.conn, consts.HeartbeatType, heartbeat); err != nil {
				g.Log().Errorf(c.ctx, "[startHeartbeat] Failed to send heartbeat: %v", err)
				// 尝试重新连接
				go c.reconnect()
				return
			}
		}
	}
}

// handleMessages 处理接收的消息
func (c *Client) handleMessages() {
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.stopChan:
			return
		default:
			msg, err := c.handler.ReceiveMessage(c.conn)
			if err != nil {
				g.Log().Errorf(c.ctx, "[handleMessages] Failed to receive message: %v", err)
				go c.reconnect()
				return
			}
			g.Log().Infof(c.ctx, "[handleMessages] Received message: %v", msg)

			// 验证消息
			if err := c.handler.VerifyMessage(msg, c.sk); err != nil {
				g.Log().Errorf(c.ctx, "[handleMessages] Message verification failed: %v", err)
				continue
			}

			// 处理消息
			switch msg.Type {
			case consts.AuthType:
				var authResp model.AuthResponse
				if err := json.Unmarshal(msg.Body, &authResp); err != nil {
					g.Log().Errorf(c.ctx, "[handleMessages] Failed to unmarshal auth response: %v", err)
					continue
				}

				if authResp.Success {
					g.Log().Infof(c.ctx, "[handleMessages] Authentication successful")
				} else {
					g.Log().Errorf(c.ctx, "[handleMessages] Authentication failed: %s", authResp.Message)
				}

			case consts.HeartbeatType:
				var heartbeat model.Heartbeat
				if err := json.Unmarshal(msg.Body, &heartbeat); err != nil {
					g.Log().Errorf(c.ctx, "[handleMessages] Failed to unmarshal heartbeat: %v", err)
					continue
				}

				g.Log().Debug(c.ctx, "[handleMessages] Received heartbeat response")

			case consts.BusinessType:
				var businessResp model.BusinessResponse
				if err := json.Unmarshal(msg.Body, &businessResp); err != nil {
					g.Log().Errorf(c.ctx, "[handleMessages] Failed to unmarshal business response: %v", err)
					continue
				}

				g.Log().Infof(c.ctx, "[handleMessages] Received business response: %s", businessResp.Message)

			default:
				g.Log().Warningf(c.ctx, "[handleMessages] Unknown message type: %s", msg.Type)
			}
		}
	}
}

// SendBusinessMessage 发送业务消息
func (c *Client) SendBusinessMessage(action consts.Action, data interface{}) error {
	if c.conn == nil {
		return gerror.New("not connected to server")
	}

	req := model.BusinessRequest{
		Action: action,
		Data:   data,
	}

	return c.handler.SendMessage(c.conn, consts.BusinessType, req)
}
