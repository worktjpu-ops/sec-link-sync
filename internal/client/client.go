package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"yl-system/pkg/config"
	"yl-system/pkg/crypto"
	"yl-system/pkg/message"
	"yl-system/pkg/protocol"
)

// Client TCP客户端
type Client struct {
	ctx      context.Context
	config   *config.ClientConfig
	conn     net.Conn
	signer   crypto.Signer
	handler  *protocol.Handler
	stopChan chan struct{}
}

// NewClient 创建新的客户端
func NewClient(ctx context.Context) *Client {
	config := config.GetClientConfig(ctx)
	signer := crypto.NewHMACSigner()
	handler := protocol.NewHandler(ctx, config, signer, "")

	return &Client{
		ctx:      ctx,
		config:   config,
		signer:   signer,
		handler:  handler,
		stopChan: make(chan struct{}),
	}
}

// Start 启动客户端
func (c *Client) Start() error {
	addr := fmt.Sprintf("%s:%d", c.config.Server.Host, c.config.Server.Port)

	// 连接到服务器
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}

	c.conn = conn
	g.Log().Infof(c.ctx, "Connected to server: %s", addr)

	// 发送认证消息
	if err := c.authenticate(); err != nil {
		conn.Close()
		return fmt.Errorf("failed to authenticate: %w", err)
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
	authReq := message.AuthRequest{
		StoreID: "store-001", // 应该从配置获取
	}

	return c.handler.SendMessage(c.conn, message.AuthType, authReq)
}

// startHeartbeat 启动心跳
func (c *Client) startHeartbeat() {
	ticker := time.NewTicker(time.Duration(c.config.Heartbeat.Interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopChan:
			return
		case <-ticker.C:
			heartbeat := message.Heartbeat{
				Status: "alive",
			}

			if err := c.handler.SendMessage(c.conn, message.HeartbeatType, heartbeat); err != nil {
				g.Log().Errorf(c.ctx, "Failed to send heartbeat: %v", err)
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
		case <-c.stopChan:
			return
		default:
			msg, err := c.handler.ReceiveMessage(c.conn)
			if err != nil {
				g.Log().Errorf(c.ctx, "Failed to receive message: %v", err)
				go c.reconnect()
				return
			}

			// 验证消息
			if err := c.handler.VerifyMessage(msg, c.config.Auth.SK); err != nil {
				g.Log().Errorf(c.ctx, "Message verification failed: %v", err)
				continue
			}

			// 处理消息
			switch msg.Type {
			case message.AuthType:
				var authResp message.AuthResponse
				if err := json.Unmarshal(msg.Body, &authResp); err != nil {
					g.Log().Errorf(c.ctx, "Failed to unmarshal auth response: %v", err)
					continue
				}

				if authResp.Success {
					g.Log().Info(c.ctx, "Authentication successful")
				} else {
					g.Log().Errorf(c.ctx, "Authentication failed: %s", authResp.Message)
				}

			case message.HeartbeatType:
				var heartbeat message.Heartbeat
				if err := json.Unmarshal(msg.Body, &heartbeat); err != nil {
					g.Log().Errorf(c.ctx, "Failed to unmarshal heartbeat: %v", err)
					continue
				}

				g.Log().Debug(c.ctx, "Received heartbeat response")

			case message.BusinessType:
				var businessResp message.BusinessResponse
				if err := json.Unmarshal(msg.Body, &businessResp); err != nil {
					g.Log().Errorf(c.ctx, "Failed to unmarshal business response: %v", err)
					continue
				}

				g.Log().Infof(c.ctx, "Received business response: %s", businessResp.Message)

			default:
				g.Log().Warningf(c.ctx, "Unknown message type: %s", msg.Type)
			}
		}
	}
}

// reconnect 重新连接
func (c *Client) reconnect() {
	g.Log().Info(c.ctx, "Attempting to reconnect...")

	// 关闭当前连接
	if c.conn != nil {
		c.conn.Close()
	}

	// 重试连接
	for {
		select {
		case <-c.stopChan:
			return
		default:
			if err := c.Start(); err != nil {
				g.Log().Errorf(c.ctx, "Reconnection failed: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}
			return
		}
	}
}

// SendBusinessMessage 发送业务消息
func (c *Client) SendBusinessMessage(action string, data interface{}) error {
	if c.conn == nil {
		return fmt.Errorf("not connected to server")
	}

	req := message.BusinessRequest{
		Action: action,
		Data:   data,
	}

	return c.handler.SendMessage(c.conn, message.BusinessType, req)
}
