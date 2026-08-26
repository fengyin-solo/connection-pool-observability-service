package retrystate

import "sync"

type State struct {
	Version int
	Status  string
}

type Store struct {
	mu    sync.RWMutex
	items map[string]State
}

func New() *Store                              { return &Store{items: make(map[string]State)} }
func (s *Store) Update(id string, state State) { s.mu.Lock(); defer s.mu.Unlock(); s.items[id] = state }
func (s *Store) Get(id string) State           { s.mu.RLock(); defer s.mu.RUnlock(); return s.items[id] }
