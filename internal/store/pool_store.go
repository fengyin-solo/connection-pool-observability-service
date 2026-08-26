package store

import (
	"strings"

	"connpool/internal/model"
)

func (s *MemoryStore) CreatePool(p *model.Pool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.pools {
		if strings.EqualFold(exist.Name, p.Name) {
			return ErrConflict
		}
	}
	s.pools[p.ID] = p
	return nil
}

func (s *MemoryStore) GetPool(id string) (*model.Pool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pools[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) GetPoolByName(name string) (*model.Pool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.pools {
		if strings.EqualFold(p.Name, name) {
			return p, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListPools() []*model.Pool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Pool, 0, len(s.pools))
	for _, p := range s.pools {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdatePool(p *model.Pool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.pools[p.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.pools {
		if exist.ID != p.ID && strings.EqualFold(exist.Name, p.Name) {
			return ErrConflict
		}
	}
	s.pools[p.ID] = p
	return nil
}

func (s *MemoryStore) DeletePool(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.pools[id]; !ok {
		return ErrNotFound
	}
	delete(s.pools, id)
	return nil
}
