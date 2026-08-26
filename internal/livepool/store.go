package livepool

import "sync"

type Store struct {
	mu    sync.RWMutex
	items map[string]string
}

func New() *Store { return &Store{items: make(map[string]string)} }

func (s *Store) Set(id, state string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[id] = state
}

func (s *Store) Snapshot() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := make(map[string]string, len(s.items))
	for k, v := range s.items {
		cp[k] = v
	}
	return cp
}
