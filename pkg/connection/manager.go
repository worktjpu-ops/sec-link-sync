package connection

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// ConnManager 连接管理器
type ConnManager struct {
	mu                sync.RWMutex
	conns             map[string]net.Conn // store_id -> connection
	ctx               context.Context
	cancel            context.CancelFunc
	heartbeatInterval time.Duration
	heartbeatTimeout  time.Duration
}

// NewConnManager 创建新的连接管理器
func NewConnManager(heartbeatInterval, heartbeatTimeout time.Duration) *ConnManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &ConnManager{
		conns:             make(map[string]net.Conn),
		ctx:               ctx,
		cancel:            cancel,
		heartbeatInterval: heartbeatInterval,
		heartbeatTimeout:  heartbeatTimeout,
	}
}

// AddConnection 添加连接
func (cm *ConnManager) AddConnection(storeID string, conn net.Conn) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.conns[storeID] = conn
	g.Log().Infof(cm.ctx, "Added connection for store: %s", storeID)
}

// RemoveConnection 移除连接
func (cm *ConnManager) RemoveConnection(storeID string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if conn, exists := cm.conns[storeID]; exists {
		conn.Close()
		delete(cm.conns, storeID)
		g.Log().Infof(cm.ctx, "Removed connection for store: %s", storeID)
	}
}

// GetConnection 获取连接
func (cm *ConnManager) GetConnection(storeID string) (net.Conn, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	conn, exists := cm.conns[storeID]
	return conn, exists
}

// GetAllConnections 获取所有连接
func (cm *ConnManager) GetAllConnections() map[string]net.Conn {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	result := make(map[string]net.Conn)
	for k, v := range cm.conns {
		result[k] = v
	}
	return result
}

// Close 关闭所有连接
func (cm *ConnManager) Close() error {
	cm.cancel()

	cm.mu.Lock()
	defer cm.mu.Unlock()

	for storeID, conn := range cm.conns {
		conn.Close()
		delete(cm.conns, storeID)
	}

	return nil
}

// GetStoreIDByConn 根据连接获取store_id
func (cm *ConnManager) GetStoreIDByConn(conn net.Conn) (string, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	for storeID, c := range cm.conns {
		if c == conn {
			return storeID, true
		}
	}
	return "", false
}
