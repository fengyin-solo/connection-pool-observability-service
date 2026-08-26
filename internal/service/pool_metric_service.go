package service

import (
	"sort"
	"time"

	"connpool/internal/model"
	"connpool/pkg/idgen"
)

func (s *Service) CreatePoolMetric(input model.PoolMetric) (*model.PoolMetric, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPool(input.PoolID); err != nil {
		return nil, model.NewValidationError("pool_id", "所属连接池不存在")
	}
	m := &model.PoolMetric{
		ID:            idgen.Hex(),
		PoolID:        input.PoolID,
		ActiveCount:   input.ActiveCount,
		IdleCount:     input.IdleCount,
		TotalBorrows:  input.TotalBorrows,
		TotalTimeouts: input.TotalTimeouts,
		AvgWaitMs:     input.AvgWaitMs,
		RecordedAt:    time.Now(),
	}
	if err := s.store.CreatePoolMetric(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) GetPoolMetric(id string) (*model.PoolMetric, error) {
	return s.store.GetPoolMetric(id)
}

func (s *Service) ListPoolMetrics(filter model.PoolMetricFilter, page, size int) ([]*model.PoolMetric, int, error) {
	all := s.store.ListPoolMetrics()
	matched := make([]*model.PoolMetric, 0, len(all))
	for _, m := range all {
		if filter.Match(m) {
			matched = append(matched, m)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].RecordedAt.After(matched[j].RecordedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.PoolMetric{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeletePoolMetric(id string) error {
	if _, err := s.store.GetPoolMetric(id); err != nil {
		return err
	}
	return s.store.DeletePoolMetric(id)
}
