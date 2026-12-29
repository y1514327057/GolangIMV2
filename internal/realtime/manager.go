package realtime

import "sync"

type Manager struct {
	mu          sync.Mutex
	connections map[uint64]*Client
}

func NewManager() *Manager {
	return &Manager{
		connections: make(map[uint64]*Client),
	}
}

func (m *Manager) Register(client *Client) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.connections[client.userID]; exists {
		return false
	}

	m.connections[client.userID] = client
	return true
}

func (m *Manager) Unregister(client *Client) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.connections[client.userID] == client {
		delete(m.connections, client.userID)
	}
}

func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	return len(m.connections)
}
