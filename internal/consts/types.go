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
	ActionSyncTest      Action = 1  // 测试动作
	ActionSyncCustomer  Action = 10 // 同步单位动作
	ActionSyncEmployee  Action = 11 // 同步员工动作
	ActionSyncWareHouse Action = 12 // 同步仓库动作
	ActionSyncProduct   Action = 13 // 同步商品动作
	ActionCreateXsdDft  Action = 20 // 创建xsd草稿动作

	ActionTest Action = 10001 // 测试动作
)
