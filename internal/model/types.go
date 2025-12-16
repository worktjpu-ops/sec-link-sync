package model

import (
	"defu.com/tunnel/internal/consts"
	"encoding/json"
)

// Message 消息结构体
type Message struct {
	AK        string             `json:"ak"`        // Access Key
	Timestamp int64              `json:"timestamp"` // 时间戳
	Nonce     string             `json:"nonce"`     // 随机数
	Signature string             `json:"signature"` // 签名
	Type      consts.MessageType `json:"type"`      // 消息类型
	Body      json.RawMessage    `json:"body"`      // 消息体
}

// AuthRequest 认证请求
type AuthRequest struct {
	StoreID int `json:"store_id"`
	CliID   int `json:"cli_id"`
}

// AuthResponse 认证响应
type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// Heartbeat 心跳消息
type Heartbeat struct {
	Status consts.HeartStatus `json:"status"`
}

// BusinessRequest 业务请求
type BusinessRequest struct {
	UUID   string        `json:"uuid"`
	Action consts.Action `json:"action"`
	Data   interface{}   `json:"data"`
}

// BusinessResponse 业务响应
type BusinessResponse struct {
	UUID    string            `json:"uuid"`
	Action  consts.Action     `json:"action"`
	Status  consts.TaskStatus `json:"status"`
	Message string            `json:"message"`
	Data    interface{}       `json:"data,omitempty"`
}
