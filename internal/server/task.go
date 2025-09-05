package server

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// TaskManager 任务管理器
type TaskManager struct {
	ctx    context.Context
	server *Server
}

// NewTaskManager 创建新的任务管理器
func NewTaskManager(ctx context.Context, server *Server) *TaskManager {
	return &TaskManager{
		ctx:    ctx,
		server: server,
	}
}

// Start 启动定时任务
func (tm *TaskManager) Start() {
	go tm.startBusinessTask()
	g.Log().Info(tm.ctx, "Task manager started")
}

// startBusinessTask 启动业务定时任务
func (tm *TaskManager) startBusinessTask() {
	ticker := time.NewTicker(30 * time.Second) // 每30秒执行一次
	defer ticker.Stop()

	for {
		select {
		case <-tm.ctx.Done():
			return
		case <-ticker.C:
			// 获取所有连接的store_id
			conns := tm.server.connManager.GetAllConnections()

			for storeID := range conns {
				// 向每个store发送业务消息
				if err := tm.sendBusinessMessage(storeID); err != nil {
					g.Log().Errorf(tm.ctx, "Failed to send business message to store %s: %v", storeID, err)
				}
			}
		}
	}
}

// sendBusinessMessage 发送业务消息
func (tm *TaskManager) sendBusinessMessage(storeID string) error {
	// 这里应该从数据库获取具体的业务数据
	data := map[string]interface{}{
		"store_id": storeID,
		"task":     "data_sync",
		"time":     time.Now().Format(time.RFC3339),
	}

	return tm.server.SendBusinessMessage(storeID, "sync_data", data)
}
