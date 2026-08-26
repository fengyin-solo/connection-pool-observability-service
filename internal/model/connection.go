package model

import (
	"strings"
	"time"
)

const (
	ConnIdle   = "idle"
	ConnActive = "active"
	ConnClosed = "closed"
)

type Connection struct {
	ID         string    `json:"id"`
	PoolID     string    `json:"pool_id"`
	Addr       string    `json:"addr"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	BorrowedAt time.Time `json:"borrowed_at"`
}

func (c *Connection) Validate() error {
	c.Addr = strings.TrimSpace(c.Addr)
	if c.Addr == "" {
		return NewValidationError("addr", "连接地址不能为空")
	}
	if c.PoolID == "" {
		return NewValidationError("pool_id", "所属连接池不能为空")
	}
	if c.Status == "" {
		c.Status = ConnIdle
	}
	if c.Status != ConnIdle && c.Status != ConnActive && c.Status != ConnClosed {
		return NewValidationError("status", "连接状态不合法")
	}
	return nil
}

type ConnectionFilter struct {
	PoolID string
	Status string
	Addr   string
}

func (f ConnectionFilter) Match(c *Connection) bool {
	if f.PoolID != "" && c.PoolID != f.PoolID {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.Addr != "" && !strings.Contains(c.Addr, f.Addr) {
		return false
	}
	return true
}
