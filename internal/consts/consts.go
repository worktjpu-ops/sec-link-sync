package consts

// MessageType 消息类型
type MessageType string

const (
	AuthType      MessageType = "auth"      // 认证消息
	HeartbeatType MessageType = "heartbeat" // 心跳消息
	BusinessType  MessageType = "business"  // 业务消息
)

type HeartStatus string

const (
	HeartStatusOk HeartStatus = "ok" // 心跳状态正常
)

type Action int

const (
	ActionTest Action = 1
)
