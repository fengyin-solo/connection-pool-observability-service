package store

import (
	"connpool/internal/model"
)

func (s *MemoryStore) CreatePoolMetric(m *model.PoolMetric) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.poolMetrics[m.ID] = m
	return nil
}

func (s *MemoryStore) GetPoolMetric(id string) (*model.PoolMetric, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.poolMetrics[id]
	if !ok {
		return nil, ErrNotFound
	}
	return m, nil
}

func (s *MemoryStore) ListPoolMetrics() []*model.PoolMetric {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.PoolMetric, 0, len(s.poolMetrics))
	for _, m := range s.poolMetrics {
		list = append(list, m)
	}
	return list
}

func (s *MemoryStore) DeletePoolMetric(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.poolMetrics[id]; !ok {
		return ErrNotFound
	}
	delete(s.poolMetrics, id)
	return nil
}
