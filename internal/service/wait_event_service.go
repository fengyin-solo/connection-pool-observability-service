package service

import (
	"sort"
	"time"

	"connpool/internal/model"
	"connpool/pkg/idgen"
)

func (s *Service) CreateWaitEvent(input model.WaitEvent) (*model.WaitEvent, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPool(input.PoolID); err != nil {
		return nil, model.NewValidationError("pool_id", "所属连接池不存在")
	}
	we := &model.WaitEvent{
		ID:         idgen.Hex(),
		PoolID:     input.PoolID,
		ClientID:   input.ClientID,
		EventType:  input.EventType,
		Message:    input.Message,
		OccurredAt: time.Now(),
	}
	if err := s.store.CreateWaitEvent(we); err != nil {
		return nil, err
	}
	return we, nil
}

func (s *Service) GetWaitEvent(id string) (*model.WaitEvent, error) {
	return s.store.GetWaitEvent(id)
}

func (s *Service) ListWaitEvents(filter model.WaitEventFilter, page, size int) ([]*model.WaitEvent, int, error) {
	all := s.store.ListWaitEvents()
	matched := make([]*model.WaitEvent, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].OccurredAt.After(matched[j].OccurredAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.WaitEvent{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteWaitEvent(id string) error {
	if _, err := s.store.GetWaitEvent(id); err != nil {
		return err
	}
	return s.store.DeleteWaitEvent(id)
}
