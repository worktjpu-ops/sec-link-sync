package message

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// MessageType 消息类型
type MessageType string

const (
	AuthType      MessageType = "auth"      // 认证消息
	HeartbeatType MessageType = "heartbeat" // 心跳消息
	BusinessType  MessageType = "business"  // 业务消息
)

// Message 消息结构体
type Message struct {
	AK        string          `json:"ak"`        // Access Key
	Timestamp int64           `json:"timestamp"` // 时间戳
	Nonce     string          `json:"nonce"`     // 随机数
	Signature string          `json:"signature"` // 签名
	Type      MessageType     `json:"type"`      // 消息类型
	Body      json.RawMessage `json:"body"`      // 消息体
}

// AuthRequest 认证请求
type AuthRequest struct {
	StoreID string `json:"store_id"`
}

// AuthResponse 认证响应
type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// Heartbeat 心跳消息
type Heartbeat struct {
	Status string `json:"status"`
}

// BusinessRequest 业务请求
type BusinessRequest struct {
	Action string      `json:"action"`
	Data   interface{} `json:"data"`
}

// BusinessResponse 业务响应
type BusinessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// NewMessage 创建新消息
func NewMessage(ak string, msgType MessageType, body interface{}) (*Message, error) {
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	return &Message{
		AK:        ak,
		Timestamp: time.Now().Unix(),
		Nonce:     uuid.New().String(),
		Type:      msgType,
		Body:      bodyBytes,
	}, nil
}
