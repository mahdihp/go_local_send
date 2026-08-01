package peer

import (
	"sync"
	"time"
)

type Manager struct {
	mu sync.RWMutex

	Peers map[string]*Peer
}

func NewManager() *Manager {
	return &Manager{
		Peers: make(map[string]*Peer),
	}
}

func (m *Manager) Update(p *Peer) {

	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.Peers[p.ID]

	// peer.Peer قبلاً وجود دارد
	if ok {

		existing.Name = p.Name
		existing.IP = p.IP
		existing.Port = p.Port
		existing.OS = p.OS
		existing.Version = p.Version

		// فقط زمان آخرین مشاهده تغییر می‌کند
		existing.LastSeen = time.Now()

		return
	}

	// peer.Peer جدید
	p.LastSeen = time.Now()

	m.Peers[p.ID] = p
}

func (m *Manager) List() []*Peer {

	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*Peer, 0, len(m.Peers))

	for _, p := range m.Peers {
		result = append(result, p)
	}

	return result
}
