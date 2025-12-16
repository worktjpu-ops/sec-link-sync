package client

import (
	"context"
	"defu.com/tunnel/internal/service"
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
	"net"
	"sync"
	"time"

	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/model"
	"defu.com/tunnel/utils/crypto"
)

// YLConn 与服务器的连接
type YLConn struct {
	ctx             context.Context
	conn            net.Conn
	signer          crypto.Signer
	handler         *ClientHandler
	stopChan        chan struct{}
	cancelChan      chan struct{}
	wg              sync.WaitGroup
	firstConnAt     int64
	lastHeartBeatAt int64

	heartbeatInterval int64
	heartbeatTimeout  int64
	auth              *model.Auth
}

// NewYLConn 创建新的客户端
func NewYLConn(ctx context.Context, conn net.Conn) *YLConn {
	auth := &model.Auth{
		StoreId: g.Cfg().MustGet(ctx, "server.auth.store_id").Int(),
		CliId:   g.Cfg().MustGet(ctx, "server.auth.cli_id").Int(),
		Ak:      g.Cfg().MustGet(ctx, "server.auth.ak").String(),
		Sk:      g.Cfg().MustGet(ctx, "server.auth.sk").String(),
	}

	signer := crypto.NewHMACSigner()
	handler := NewHandler(ctx, signer, auth)

	return &YLConn{
		ctx:         ctx,
		conn:        conn,
		signer:      signer,
		handler:     handler,
		stopChan:    make(chan struct{}),
		cancelChan:  make(chan struct{}),
		wg:          sync.WaitGroup{},
		firstConnAt: gtime.Now().Unix(),

		heartbeatInterval: g.Cfg().MustGet(ctx, "server.heartbeat.interval").Int64(),
		heartbeatTimeout:  g.Cfg().MustGet(ctx, "server.heartbeat.timeout").Int64(),
		auth:              auth,
	}
}
func (c *YLConn) Done() chan struct{} {
	return c.cancelChan
}

// Cancel 取消客户端
func (c *YLConn) Cancel() {
	close(c.cancelChan)
	g.Log().Infof(c.ctx, "[Client] Connection canceled")
}

// Stop 停止客户端
func (c *YLConn) Stop() {
	close(c.stopChan)
	c.wg.Wait()
	g.Log().Infof(c.ctx, "[Client] Connection stopped")
}

// Start 启动客户端
func (c *YLConn) Start() error {
	// 启动消息处理goroutine
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		c.handleMessages()
	}()
	if err := c.toAuthenticate(); err != nil {
		return gerror.Wrap(err, "failed to toAuthenticate")
	}
	// 启动心跳goroutine
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		c.startHeartbeat()
	}()

	// 启动后发送测试业务消息
	//c.wg.Add(1)
	//go func() {
	//	defer c.wg.Done()
	//	c.startTask()
	//}()

	return nil
}

// toAuthenticate 发送认证消息
func (c *YLConn) toAuthenticate() error {
	authReq := model.AuthRequest{
		StoreID: c.auth.StoreId, // 应该从配置获取
		CliID:   c.auth.CliId,   // 应该从配置获取
	}

	return c.handler.SendMessage(c.conn, consts.AuthType, authReq)
}

// handleMessages 处理接收的消息
func (c *YLConn) handleMessages() {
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
				c.Cancel()
				return
			}
			g.Log().Infof(c.ctx, "[handleMessages] Received message: %+v, Body: %s", msg, msg.Body)

			// 验证消息
			if err := c.handler.VerifyMessage(msg, c.auth.Sk); err != nil {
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
					g.Log().Infof(c.ctx, "[handleMessages] Authentication successful: %#v", authResp)
				} else {
					g.Log().Errorf(c.ctx, "[handleMessages] Authentication failed: %#v", authResp)
					// 尝试重新连接
					c.Cancel()
					return
				}

			case consts.HeartbeatType:
				var heartbeat model.Heartbeat
				if err := json.Unmarshal(msg.Body, &heartbeat); err != nil {
					g.Log().Errorf(c.ctx, "[handleMessages] Failed to unmarshal heartbeat: %v", err)
					continue
				}
				c.lastHeartBeatAt = gtime.Now().Unix()

				g.Log().Infof(c.ctx, "[handleMessages] Received heartbeat response: %#v", heartbeat)

			case consts.BusinessReq:
				if err := c.HandleSrvReq(msg); err != nil {
					g.Log().Errorf(c.ctx, "[handleMessages] Failed to handle business: %v", err)
					return
				}
			case consts.BusinessResp:
				if err := c.HandleSrvResp(msg); err != nil {
					g.Log().Errorf(c.ctx, "[handleMessages] Failed to handle business response: %v", err)
					return
				}

			default:
				g.Log().Warningf(c.ctx, "[handleMessages] Unknown message type: %s", msg.Type)
			}
		}
	}
}

// startHeartbeat 启动心跳
func (c *YLConn) startHeartbeat() {
	ticker := time.NewTicker(time.Duration(c.heartbeatInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.stopChan:
			return
		case <-ticker.C:
			// 检查是否超时
			if c.lastHeartBeatAt == 0 {
				if c.firstConnAt+c.heartbeatTimeout < gtime.Now().Unix() {
					g.Log().Errorf(c.ctx, "[startHeartbeat] Heartbeat timeout, last heartbeat at: %v", time.Unix(c.lastHeartBeatAt, 0))
					// 尝试重新连接
					c.Cancel()
					return
				}
			} else {
				if c.lastHeartBeatAt+c.heartbeatTimeout < gtime.Now().Unix() {
					g.Log().Errorf(c.ctx, "[startHeartbeat] Heartbeat timeout, last heartbeat at: %v", time.Unix(c.lastHeartBeatAt, 0))
					// 尝试重新连接
					c.Cancel()
					return
				}
			}

			body := model.Heartbeat{
				Status: consts.HeartStatusOk,
			}

			if err := c.handler.SendMessage(c.conn, consts.HeartbeatType, body); err != nil {
				g.Log().Errorf(c.ctx, "[startHeartbeat] Failed to send heartbeat: %v", err)
				// 尝试重新连接
				c.Cancel()
				return
			}
		}
	}
}

// startTask 启动任务
func (c *YLConn) startTask() {
	ticker := time.NewTicker(time.Duration(c.heartbeatInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.stopChan:
			return
		case <-ticker.C:
			body := model.BusinessRequest{
				UUID:   uuid.New().String(),
				Action: consts.ActionTest,
				Data: map[string]interface{}{
					"test": "data",
				},
			}

			if err := c.handler.SendMessage(c.conn, consts.BusinessReq, body); err != nil {
				g.Log().Errorf(c.ctx, "[startTask] Failed to send business request: %v", err)
				// 尝试重新连接
				c.Cancel()
			}
			return
			//default:
			//
			//	businessReq := &model.BusinessRequest{
			//		UUID:   uuid.New().String(),
			//		Action: consts.ActionTest,
			//		Data: map[string]interface{}{
			//			"test": "data",
			//		},
			//	}
			//	// 调用回调函数处理业务逻辑
			//	resp, err := service.Callback().HandleSrvReq(c.ctx, businessReq, c.auth.StoreId)
			//	if err != nil {
			//		g.Log().Errorf(c.ctx, "[Handler] Business request failed: %v", err)
			//	}
			//	g.Log().Infof(c.ctx, "[Handler] Business request: %+v", resp)
		}
	}
}

// HandleSrvReq 处理业务消息
func (c *YLConn) HandleSrvReq(msg *model.Message) error {
	var businessReq *model.BusinessRequest
	if err := json.Unmarshal(msg.Body, &businessReq); err != nil {
		return gerror.Wrap(err, "failed to unmarshal business request")
	}

	g.Log().Infof(c.ctx, "[Handler] Client business: %+v", businessReq)

	// 调用回调函数处理业务逻辑
	resp, err := service.Callback().HandleSrvReq(c.ctx, businessReq, c.auth)
	if err != nil {
		g.Log().Errorf(c.ctx, "[Handler] Business request failed: %v", err)
	}

	// 服务器模式
	return c.handler.SendMessage(c.conn, consts.BusinessResp, resp)
}

// HandleSrvResp 处理业务消息
func (c *YLConn) HandleSrvResp(msg *model.Message) error {
	var businessResp *model.BusinessResponse
	if err := json.Unmarshal(msg.Body, &businessResp); err != nil {
		return gerror.Wrap(err, "failed to unmarshal business response")
	}

	g.Log().Infof(c.ctx, "[Handler] Client business response: %+v", businessResp)

	// 调用回调函数处理业务逻辑
	if err := service.Callback().HandleSrvResp(c.ctx, businessResp); err != nil {
		g.Log().Errorf(c.ctx, "[Handler] Business response failed: %v", err)
		return err
	}
	return nil
}
