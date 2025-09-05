package protocol

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"yl-system/pkg/config"
	"yl-system/pkg/connection"
	"yl-system/pkg/crypto"
	"yl-system/pkg/message"
)

// Handler 协议处理器
type Handler struct {
	ctx         context.Context
	config      *config.ClientConfig
	signer      crypto.Signer
	connManager *connection.ConnManager
	storeID     string
}

// NewHandler 创建新的协议处理器
func NewHandler(ctx context.Context, config *config.ClientConfig, signer crypto.Signer, storeID string) *Handler {
	return &Handler{
		ctx:     ctx,
		config:  config,
		signer:  signer,
		storeID: storeID,
	}
}

// NewServerHandler 创建服务器协议处理器
func NewServerHandler(ctx context.Context, connManager *connection.ConnManager, signer crypto.Signer) *Handler {
	return &Handler{
		ctx:         ctx,
		connManager: connManager,
		signer:      signer,
	}
}

// SendMessage 发送消息
func (h *Handler) SendMessage(conn net.Conn, msgType message.MessageType, body interface{}) error {
	msg, err := message.NewMessage(h.config.Auth.AK, msgType, body)
	if err != nil {
		return fmt.Errorf("failed to create message: %w", err)
	}

	// 生成签名
	signatureData := crypto.GenerateSignatureData(msg.Timestamp, msg.Nonce, msg.Body)
	msg.Signature = h.signer.Sign(signatureData, h.config.Auth.SK)

	// 序列化消息
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// 发送消息
	writer := bufio.NewWriter(conn)
	_, err = writer.WriteString(string(data) + "\n")
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	return writer.Flush()
}

// SendServerMessage 服务器发送消息
func (h *Handler) SendServerMessage(conn net.Conn, ak, sk string, msgType message.MessageType, body interface{}) error {
	msg, err := message.NewMessage(ak, msgType, body)
	if err != nil {
		return fmt.Errorf("failed to create message: %w", err)
	}

	// 生成签名
	signatureData := crypto.GenerateSignatureData(msg.Timestamp, msg.Nonce, msg.Body)
	msg.Signature = h.signer.Sign(signatureData, sk)

	// 序列化消息
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// 发送消息
	writer := bufio.NewWriter(conn)
	_, err = writer.WriteString(string(data) + "\n")
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	return writer.Flush()
}

// ReceiveMessage 接收消息
func (h *Handler) ReceiveMessage(conn net.Conn) (*message.Message, error) {
	reader := bufio.NewReader(conn)
	data, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read message: %w", err)
	}

	var msg message.Message
	if err := json.Unmarshal([]byte(data), &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %w", err)
	}

	return &msg, nil
}

// VerifyMessage 验证消息
func (h *Handler) VerifyMessage(msg *message.Message, secretKey string) error {
	signatureData := crypto.GenerateSignatureData(msg.Timestamp, msg.Nonce, msg.Body)

	if !h.signer.Verify(signatureData, msg.Signature, secretKey) {
		return fmt.Errorf("invalid signature")
	}

	// 检查时间戳是否过期（5分钟）
	if time.Now().Unix()-msg.Timestamp > 300 {
		return fmt.Errorf("message expired")
	}

	return nil
}

// HandleAuth 处理认证请求
func (h *Handler) HandleAuth(conn net.Conn, msg *message.Message) error {
	var authReq message.AuthRequest
	if err := json.Unmarshal(msg.Body, &authReq); err != nil {
		return fmt.Errorf("failed to unmarshal auth request: %w", err)
	}

	// 这里应该从数据库验证AK/SK
	// 简化处理：直接认为认证成功
	g.Log().Infof(h.ctx, "Client authenticated for store: %s", authReq.StoreID)

	// 添加连接到管理器
	if h.connManager != nil {
		h.connManager.AddConnection(authReq.StoreID, conn)
	}

	resp := message.AuthResponse{
		Success: true,
		Message: "Authentication successful",
	}

	return h.SendServerMessage(conn, msg.AK, "server-secret-key", message.AuthType, resp)
}

// HandleHeartbeat 处理心跳消息
func (h *Handler) HandleHeartbeat(conn net.Conn, msg *message.Message) error {
	var heartbeat message.Heartbeat
	if err := json.Unmarshal(msg.Body, &heartbeat); err != nil {
		return fmt.Errorf("failed to unmarshal heartbeat: %w", err)
	}

	g.Log().Debug(h.ctx, "Received heartbeat")

	resp := message.Heartbeat{
		Status: "ok",
	}

	if h.config != nil {
		return h.SendMessage(conn, message.HeartbeatType, resp)
	} else {
		// 服务器模式
		storeID, _ := h.connManager.GetStoreIDByConn(conn)
		return h.SendServerMessage(conn, storeID, "server-secret-key", message.HeartbeatType, resp)
	}
}

// HandleBusiness 处理业务消息
func (h *Handler) HandleBusiness(conn net.Conn, msg *message.Message) error {
	var businessReq message.BusinessRequest
	if err := json.Unmarshal(msg.Body, &businessReq); err != nil {
		return fmt.Errorf("failed to unmarshal business request: %w", err)
	}

	g.Log().Infof(h.ctx, "Received business request: %s", businessReq.Action)

	// 这里应该根据action处理具体的业务逻辑
	resp := message.BusinessResponse{
		Success: true,
		Message: "Business processed successfully",
		Data:    map[string]interface{}{"result": "success"},
	}

	if h.config != nil {
		return h.SendMessage(conn, message.BusinessType, resp)
	} else {
		// 服务器模式
		storeID, _ := h.connManager.GetStoreIDByConn(conn)
		return h.SendServerMessage(conn, storeID, "server-secret-key", message.BusinessType, resp)
	}
}
