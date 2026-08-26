package store

import (
	"connpool/internal/model"
)

func (s *MemoryStore) CreateWaitEvent(e *model.WaitEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.waitEvents[e.ID] = e
	return nil
}

func (s *MemoryStore) GetWaitEvent(id string) (*model.WaitEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.waitEvents[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) ListWaitEvents() []*model.WaitEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.WaitEvent, 0, len(s.waitEvents))
	for _, e := range s.waitEvents {
		list = append(list, e)
	}
	return list
}

func (s *MemoryStore) DeleteWaitEvent(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.waitEvents[id]; !ok {
		return ErrNotFound
	}
	delete(s.waitEvents, id)
	return nil
}
