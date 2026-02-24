package grpcbridge

import (
	"sync"
	"time"
)

// Manager manages connection pools keyed by agent ID (gRPC address).
type Manager struct {
	mu      sync.Mutex
	pools   map[string]*Pool
	maxSize int
	timeout time.Duration
}

func NewManager(maxSize int, timeout time.Duration) *Manager {
	return &Manager{
		pools:   make(map[string]*Pool),
		maxSize: maxSize,
		timeout: timeout,
	}
}

func (m *Manager) PoolFor(addr string) *Pool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if p, ok := m.pools[addr]; ok {
		return p
	}
	p := NewPool(addr, m.maxSize, m.timeout)
	m.pools[addr] = p
	return p
}

func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.pools {
		p.Close()
	}
}
