package model

import (
	"strings"
	"time"
)

const (
	PoolRunning  = "running"
	PoolPaused   = "paused"
	PoolDraining = "draining"
	PoolClosed   = "closed"
)

var poolTransitions = map[string]map[string]bool{
	PoolRunning:  {PoolPaused: true, PoolDraining: true},
	PoolPaused:   {PoolRunning: true, PoolDraining: true},
	PoolDraining: {PoolClosed: true},
}

func CanTransition(from, to string) bool {
	if m, ok := poolTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Pool struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	MaxSize       int       `json:"max_size"`
	MinIdle       int       `json:"min_idle"`
	MaxIdle       int       `json:"max_idle"`
	IdleTimeoutMs int       `json:"idle_timeout_ms"`
	MaxWaitMs     int       `json:"max_wait_ms"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (p *Pool) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return NewValidationError("name", "连接池名称不能为空")
	}
	if p.MaxSize <= 0 {
		return NewValidationError("max_size", "最大连接数必须大于 0")
	}
	if p.MinIdle < 0 {
		return NewValidationError("min_idle", "最小空闲数不能小于 0")
	}
	if p.MaxIdle < 0 {
		return NewValidationError("max_idle", "最大空闲数不能小于 0")
	}
	if p.MinIdle > p.MaxIdle {
		return NewValidationError("min_idle", "最小空闲数不能大于最大空闲数")
	}
	if p.MaxIdle > p.MaxSize {
		return NewValidationError("max_idle", "最大空闲数不能大于最大连接数")
	}
	if p.IdleTimeoutMs < 0 {
		return NewValidationError("idle_timeout_ms", "空闲超时不能小于 0")
	}
	if p.MaxWaitMs < 0 {
		return NewValidationError("max_wait_ms", "最大等待时间不能小于 0")
	}
	if p.Status == "" {
		p.Status = PoolRunning
	}
	if p.Status != PoolRunning && p.Status != PoolPaused && p.Status != PoolDraining && p.Status != PoolClosed {
		return NewValidationError("status", "连接池状态不合法")
	}
	return nil
}

type PoolFilter struct {
	Status  string
	Keyword string
}

func (f PoolFilter) Match(p *Pool) bool {
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.Name), k) {
			return false
		}
	}
	return true
}
