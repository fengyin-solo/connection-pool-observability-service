package service

import (
	"sort"
	"time"

	"connpool/internal/model"
	"connpool/pkg/idgen"
)

func (s *Service) CreateBorrowRecord(input model.BorrowRecord) (*model.BorrowRecord, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPool(input.PoolID); err != nil {
		return nil, model.NewValidationError("pool_id", "所属连接池不存在")
	}
	if _, err := s.store.GetConnection(input.ConnectionID); err != nil {
		return nil, model.NewValidationError("connection_id", "连接不存在")
	}
	now := time.Now()
	br := &model.BorrowRecord{
		ID:           idgen.Hex(),
		PoolID:       input.PoolID,
		ConnectionID: input.ConnectionID,
		ClientID:     input.ClientID,
		BorrowedAt:   now,
		Status:       model.BorrowActive,
	}
	if err := s.store.CreateBorrowRecord(br); err != nil {
		return nil, err
	}
	return br, nil
}

func (s *Service) GetBorrowRecord(id string) (*model.BorrowRecord, error) {
	return s.store.GetBorrowRecord(id)
}

func (s *Service) ListBorrowRecords(filter model.BorrowRecordFilter, page, size int) ([]*model.BorrowRecord, int, error) {
	all := s.store.ListBorrowRecords()
	matched := make([]*model.BorrowRecord, 0, len(all))
	for _, br := range all {
		if filter.Match(br) {
			matched = append(matched, br)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].BorrowedAt.After(matched[j].BorrowedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.BorrowRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateBorrowRecord(id string, input model.BorrowRecord) (*model.BorrowRecord, error) {
	br, err := s.store.GetBorrowRecord(id)
	if err != nil {
		return nil, err
	}
	if input.Status != "" {
		br.Status = input.Status
	}
	if input.ReturnedAt.IsZero() {
		br.ReturnedAt = input.ReturnedAt
	}
	if input.DurationMs > 0 {
		br.DurationMs = input.DurationMs
	}
	if err := br.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateBorrowRecord(br); err != nil {
		return nil, err
	}
	return br, nil
}

func (s *Service) DeleteBorrowRecord(id string) error {
	if _, err := s.store.GetBorrowRecord(id); err != nil {
		return err
	}
	return s.store.DeleteBorrowRecord(id)
}

func (s *Service) BatchDeleteBorrowRecord(ids []string) error {
	return s.store.DeleteBorrowRecordsByIDs(ids)
}

func (s *Service) BorrowConnection(poolID, clientID string) (*model.BorrowRecord, error) {
	pool, err := s.store.GetPool(poolID)
	if err != nil {
		return nil, model.NewValidationError("pool_id", "连接池不存在")
	}
	if pool.Status != model.PoolRunning {
		return nil, model.NewValidationError("pool", "连接池非运行状态，无法租借")
	}
	all := s.store.ListConnections()
	for _, c := range all {
		if c.PoolID == poolID && c.Status == model.ConnIdle {
			now := time.Now()
			c.Status = model.ConnActive
			c.BorrowedAt = now
			c.LastUsedAt = now
			if err := s.store.UpdateConnection(c); err != nil {
				return nil, err
			}
			br := &model.BorrowRecord{
				ID:           idgen.Hex(),
				PoolID:       poolID,
				ConnectionID: c.ID,
				ClientID:     clientID,
				BorrowedAt:   now,
				Status:       model.BorrowActive,
			}
			if err := s.store.CreateBorrowRecord(br); err != nil {
				c.Status = model.ConnIdle
				c.BorrowedAt = time.Time{}
				_ = s.store.UpdateConnection(c)
				return nil, err
			}
			return br, nil
		}
	}
	we := &model.WaitEvent{
		ID:         idgen.Hex(),
		PoolID:     poolID,
		ClientID:   clientID,
		EventType:  model.EventExhausted,
		Message:    "连接池无空闲连接",
		OccurredAt: time.Now(),
	}
	_ = s.store.CreateWaitEvent(we)
	return nil, model.NewValidationError("pool", "连接池无空闲连接")
}

func (s *Service) ReturnConnection(recordID string) (*model.BorrowRecord, error) {
	br, err := s.store.GetBorrowRecord(recordID)
	if err != nil {
		return nil, err
	}
	if br.Status != model.BorrowActive {
		return nil, model.NewValidationError("status", "租借记录非活跃状态，无法归还")
	}
	c, err := s.store.GetConnection(br.ConnectionID)
	if err != nil {
		return nil, model.NewValidationError("connection_id", "连接不存在")
	}
	now := time.Now()
	c.Status = model.ConnIdle
	c.LastUsedAt = now
	if err := s.store.UpdateConnection(c); err != nil {
		return nil, err
	}
	br.Status = model.BorrowReturned
	br.ReturnedAt = now
	br.DurationMs = now.Sub(br.BorrowedAt).Milliseconds()
	if err := s.store.UpdateBorrowRecord(br); err != nil {
		return nil, err
	}
	we := &model.WaitEvent{
		ID:         idgen.Hex(),
		PoolID:     br.PoolID,
		ClientID:   br.ClientID,
		EventType:  model.EventRelease,
		Message:    "连接已归还",
		OccurredAt: now,
	}
	_ = s.store.CreateWaitEvent(we)
	return br, nil
}
