package service

import (
	"sort"
	"time"

	"connpool/internal/model"
	"connpool/pkg/idgen"
)

func (s *Service) CreateConnection(input model.Connection) (*model.Connection, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPool(input.PoolID); err != nil {
		return nil, model.NewValidationError("pool_id", "所属连接池不存在")
	}
	now := time.Now()
	c := &model.Connection{
		ID:         idgen.Hex(),
		PoolID:     input.PoolID,
		Addr:       input.Addr,
		Status:     model.ConnIdle,
		CreatedAt:  now,
		LastUsedAt: now,
	}
	if err := s.store.CreateConnection(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetConnection(id string) (*model.Connection, error) {
	return s.store.GetConnection(id)
}

func (s *Service) ListConnections(filter model.ConnectionFilter, page, size int) ([]*model.Connection, int, error) {
	all := s.store.ListConnections()
	matched := make([]*model.Connection, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Connection{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateConnection(id string, input model.Connection) (*model.Connection, error) {
	c, err := s.store.GetConnection(id)
	if err != nil {
		return nil, err
	}
	if input.Addr != "" {
		c.Addr = input.Addr
	}
	if input.Status != "" {
		c.Status = input.Status
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateConnection(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteConnection(id string) error {
	if _, err := s.store.GetConnection(id); err != nil {
		return err
	}
	return s.store.DeleteConnection(id)
}

func (s *Service) BatchCreateConnections(poolID string, addrs []string) ([]*model.Connection, error) {
	if _, err := s.store.GetPool(poolID); err != nil {
		return nil, model.NewValidationError("pool_id", "所属连接池不存在")
	}
	result := make([]*model.Connection, 0, len(addrs))
	for _, addr := range addrs {
		if addr == "" {
			continue
		}
		c, err := s.CreateConnection(model.Connection{PoolID: poolID, Addr: addr})
		if err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, nil
}

func (s *Service) BatchCloseConnectionsByPool(poolID string) error {
	if _, err := s.store.GetPool(poolID); err != nil {
		return model.NewValidationError("pool_id", "所属连接池不存在")
	}
	all := s.store.ListConnections()
	for _, c := range all {
		if c.PoolID == poolID && c.Status != model.ConnClosed {
			c.Status = model.ConnClosed
			c.UpdatedAt = time.Now()
			_ = s.store.UpdateConnection(c)
		}
	}
	return nil
}
