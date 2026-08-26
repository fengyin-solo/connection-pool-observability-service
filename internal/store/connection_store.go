package store

import (
	"sort"

	"connpool/internal/model"
)

func (s *MemoryStore) CreateConnection(c *model.Connection) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.connections[c.ID] = c
	return nil
}

func (s *MemoryStore) GetConnection(id string) (*model.Connection, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.connections[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListConnections() []*model.Connection {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Connection, 0, len(s.connections))
	for _, c := range s.connections {
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].CreatedAt.Equal(list[j].CreatedAt) {
			return list[i].ID < list[j].ID
		}
		return list[i].CreatedAt.Before(list[j].CreatedAt)
	})
	return list
}

func (s *MemoryStore) UpdateConnection(c *model.Connection) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.connections[c.ID]; !ok {
		return ErrNotFound
	}
	s.connections[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteConnection(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.connections[id]; !ok {
		return ErrNotFound
	}
	delete(s.connections, id)
	return nil
}

func (s *MemoryStore) DeleteConnectionsByPool(poolID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, c := range s.connections {
		if c.PoolID == poolID {
			delete(s.connections, id)
		}
	}
	return nil
}
