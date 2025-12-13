package consts

// TaskStatus 0:待处理,10:处理中,20:已处理,30:处理失败
type TaskStatus int

const (
	TaskStatusPending    TaskStatus = 0  // 待处理
	TaskStatusProcessing TaskStatus = 10 // 处理中
	TaskStatusProcessed  TaskStatus = 20 // 已处理
	TaskStatusFailed     TaskStatus = 30 // 处理失败
)

// SyncMode 同步模式
type SyncMode int

const (
	SyncModeFull SyncMode = 0 // 全量同步
	SyncModeInc  SyncMode = 1 // 增量同步
)
