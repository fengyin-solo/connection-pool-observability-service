package service

import (
	"sort"
	"time"

	"connpool/internal/model"
	"connpool/pkg/idgen"
)

func (s *Service) CreatePool(input model.Pool) (*model.Pool, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	p := &model.Pool{
		ID:            idgen.Hex(),
		Name:          input.Name,
		MaxSize:       input.MaxSize,
		MinIdle:       input.MinIdle,
		MaxIdle:       input.MaxIdle,
		IdleTimeoutMs: input.IdleTimeoutMs,
		MaxWaitMs:     input.MaxWaitMs,
		Status:        input.Status,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.store.CreatePool(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetPool(id string) (*model.Pool, error) {
	return s.store.GetPool(id)
}

func (s *Service) ListPools(filter model.PoolFilter, page, size int) ([]*model.Pool, int, error) {
	all := s.store.ListPools()
	matched := make([]*model.Pool, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Pool{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdatePool(id string, input model.Pool) (*model.Pool, error) {
	p, err := s.store.GetPool(id)
	if err != nil {
		return nil, err
	}
	if input.Status != "" && input.Status != p.Status {
		if !model.CanTransition(p.Status, input.Status) {
			return nil, model.NewValidationError("status", "状态流转不合法")
		}
		p.Status = input.Status
	}
	if input.Name != "" {
		p.Name = input.Name
	}
	if input.MaxSize > 0 {
		p.MaxSize = input.MaxSize
	}
	if input.MinIdle >= 0 {
		p.MinIdle = input.MinIdle
	}
	if input.MaxIdle >= 0 {
		p.MaxIdle = input.MaxIdle
	}
	if input.IdleTimeoutMs >= 0 {
		p.IdleTimeoutMs = input.IdleTimeoutMs
	}
	if input.MaxWaitMs >= 0 {
		p.MaxWaitMs = input.MaxWaitMs
	}
	p.UpdatedAt = time.Now()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePool(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) DeletePool(id string) error {
	if _, err := s.store.GetPool(id); err != nil {
		return err
	}
	return s.store.DeletePool(id)
}
