package realtime

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Manager struct {
	mu          sync.Mutex
	connections map[uint64]*websocket.Conn
}
//构造函数
func NewManager() *Manager {
	return &Manager{
		connections: make(map[uint64]*websocket.Conn),
	}
}

// Register 登记连接；该账号已有连接时返回 false。
func (m *Manager) Register(
	userID uint64,
	conn *websocket.Conn,
) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.connections[userID]; exists {
		return false
	}

	m.connections[userID] = conn
	return true
}

// Unregister 移除指定连接。
func (m *Manager) Unregister(
	userID uint64,
	conn *websocket.Conn,
) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.connections[userID] == conn {
		delete(m.connections, userID)
	}
}

// Count 返回已登记的连接数。
func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	return len(m.connections)
}
