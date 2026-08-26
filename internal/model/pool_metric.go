package model

import (
	"time"
)

type PoolMetric struct {
	ID            string    `json:"id"`
	PoolID        string    `json:"pool_id"`
	ActiveCount   int       `json:"active_count"`
	IdleCount     int       `json:"idle_count"`
	TotalBorrows  int64     `json:"total_borrows"`
	TotalTimeouts int64     `json:"total_timeouts"`
	AvgWaitMs     int64     `json:"avg_wait_ms"`
	RecordedAt    time.Time `json:"recorded_at"`
}

func (m *PoolMetric) Validate() error {
	if m.PoolID == "" {
		return NewValidationError("pool_id", "所属连接池不能为空")
	}
	if m.ActiveCount < 0 {
		return NewValidationError("active_count", "活跃连接数不能小于 0")
	}
	if m.IdleCount < 0 {
		return NewValidationError("idle_count", "空闲连接数不能小于 0")
	}
	if m.TotalBorrows < 0 {
		return NewValidationError("total_borrows", "总租借次数不能小于 0")
	}
	if m.TotalTimeouts < 0 {
		return NewValidationError("total_timeouts", "总超时次数不能小于 0")
	}
	if m.AvgWaitMs < 0 {
		return NewValidationError("avg_wait_ms", "平均等待时间不能小于 0")
	}
	return nil
}

type PoolMetricFilter struct {
	PoolID string
}

func (f PoolMetricFilter) Match(m *PoolMetric) bool {
	if f.PoolID != "" && m.PoolID != f.PoolID {
		return false
	}
	return true
}
