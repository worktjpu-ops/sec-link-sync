package consts

// MessageType 消息类型
type MessageType int8

const (
	AuthType      MessageType = 1  // 认证消息
	HeartbeatType MessageType = 2  // 心跳消息
	BusinessReq   MessageType = 10 // 业务消息
	BusinessResp  MessageType = 11 // 业务消息

)

type HeartStatus int8

const (
	HeartStatusOk      HeartStatus = 1 // 心跳状态正常
	HeartStatusTimeout HeartStatus = 2 // 心跳状态超时
)

type Action int

const (
	ActionTest Action = 10001 // 测试动作
)
