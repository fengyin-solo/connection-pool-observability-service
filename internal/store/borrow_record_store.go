package store

import (
	"connpool/internal/model"
)

func (s *MemoryStore) CreateBorrowRecord(br *model.BorrowRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.borrowRecords[br.ID] = br
	return nil
}

func (s *MemoryStore) GetBorrowRecord(id string) (*model.BorrowRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	br, ok := s.borrowRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	return br, nil
}

func (s *MemoryStore) ListBorrowRecords() []*model.BorrowRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.BorrowRecord, 0, len(s.borrowRecords))
	for _, br := range s.borrowRecords {
		list = append(list, br)
	}
	return list
}

func (s *MemoryStore) UpdateBorrowRecord(br *model.BorrowRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.borrowRecords[br.ID]; !ok {
		return ErrNotFound
	}
	s.borrowRecords[br.ID] = br
	return nil
}

func (s *MemoryStore) DeleteBorrowRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.borrowRecords[id]; !ok {
		return ErrNotFound
	}
	delete(s.borrowRecords, id)
	return nil
}

func (s *MemoryStore) DeleteBorrowRecordsByIDs(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		delete(s.borrowRecords, id)
	}
	return nil
}
