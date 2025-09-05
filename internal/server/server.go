package server

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"yl-system/pkg/config"
	"yl-system/pkg/connection"
	"yl-system/pkg/crypto"
	"yl-system/pkg/message"
	"yl-system/pkg/protocol"
)

// Server TCP服务器
type Server struct {
	ctx         context.Context
	config      *config.ServerConfig
	listener    net.Listener
	connManager *connection.ConnManager
	signer      crypto.Signer
	handler     *protocol.Handler
	stopChan    chan struct{}
}

// NewServer 创建新的服务器
func NewServer(ctx context.Context) *Server {
	config := config.GetServerConfig(ctx)
	connManager := connection.NewConnManager(
		time.Duration(config.Heartbeat.Interval)*time.Second,
		time.Duration(config.Heartbeat.Timeout)*time.Second,
	)
	signer := crypto.NewHMACSigner()
	handler := protocol.NewServerHandler(ctx, connManager, signer)

	return &Server{
		ctx:         ctx,
		config:      config,
		connManager: connManager,
		signer:      signer,
		handler:     handler,
		stopChan:    make(chan struct{}),
	}
}

// Start 启动服务器
func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	s.listener = listener
	g.Log().Infof(s.ctx, "Server started on %s", addr)

	// 启动心跳检查goroutine
	go s.startHeartbeatChecker()

	// 接受连接
	for {
		select {
		case <-s.stopChan:
			return nil
		default:
			conn, err := listener.Accept()
			if err != nil {
				g.Log().Errorf(s.ctx, "Failed to accept connection: %v", err)
				continue
			}

			go s.handleConnection(conn)
		}
	}
}

// Stop 停止服务器
func (s *Server) Stop() error {
	close(s.stopChan)

	if s.listener != nil {
		s.listener.Close()
	}

	return s.connManager.Close()
}

// handleConnection 处理连接
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	g.Log().Infof(s.ctx, "New connection from %s", conn.RemoteAddr())

	for {
		select {
		case <-s.stopChan:
			return
		default:
			msg, err := s.handler.ReceiveMessage(conn)
			if err != nil {
				g.Log().Errorf(s.ctx, "Failed to receive message: %v", err)
				return
			}

			// 从数据库获取对应的secret key（这里简化处理）
			secretKey := "server-secret-key"

			// 验证消息
			if err := s.handler.VerifyMessage(msg, secretKey); err != nil {
				g.Log().Errorf(s.ctx, "Message verification failed: %v", err)
				continue
			}

			// 处理消息
			switch msg.Type {
			case message.AuthType:
				if err := s.handler.HandleAuth(conn, msg); err != nil {
					g.Log().Errorf(s.ctx, "Failed to handle auth: %v", err)
					return
				}
			case message.HeartbeatType:
				if err := s.handler.HandleHeartbeat(conn, msg); err != nil {
					g.Log().Errorf(s.ctx, "Failed to handle heartbeat: %v", err)
					return
				}
			case message.BusinessType:
				if err := s.handler.HandleBusiness(conn, msg); err != nil {
					g.Log().Errorf(s.ctx, "Failed to handle business: %v", err)
					return
				}
			default:
				g.Log().Warningf(s.ctx, "Unknown message type: %s", msg.Type)
			}
		}
	}
}

// startHeartbeatChecker 启动心跳检查
func (s *Server) startHeartbeatChecker() {
	ticker := time.NewTicker(time.Duration(s.config.Heartbeat.Interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopChan:
			return
		case <-ticker.C:
			// 检查所有连接的心跳超时
			// 这里简化处理，实际应该记录最后心跳时间
			g.Log().Debug(s.ctx, "Checking heartbeat...")
		}
	}
}

// SendBusinessMessage 向指定store发送业务消息
func (s *Server) SendBusinessMessage(storeID string, action string, data interface{}) error {
	conn, exists := s.connManager.GetConnection(storeID)
	if !exists {
		return fmt.Errorf("no connection found for store: %s", storeID)
	}

	req := message.BusinessRequest{
		Action: action,
		Data:   data,
	}

	// 从数据库获取对应的secret key和AK
	ak := storeID + "-ak"
	sk := "server-secret-key"

	return s.handler.SendServerMessage(conn, ak, sk, message.BusinessType, req)
}
