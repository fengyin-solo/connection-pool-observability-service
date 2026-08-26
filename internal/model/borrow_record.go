package model

import (
	"strings"
	"time"
)

const (
	BorrowActive   = "active"
	BorrowReturned = "returned"
	BorrowTimeout  = "timeout"
)

type BorrowRecord struct {
	ID           string    `json:"id"`
	PoolID       string    `json:"pool_id"`
	ConnectionID string    `json:"connection_id"`
	ClientID     string    `json:"client_id"`
	BorrowedAt   time.Time `json:"borrowed_at"`
	ReturnedAt   time.Time `json:"returned_at"`
	DurationMs   int64     `json:"duration_ms"`
	Status       string    `json:"status"`
}

func (b *BorrowRecord) Validate() error {
	b.ClientID = strings.TrimSpace(b.ClientID)
	if b.PoolID == "" {
		return NewValidationError("pool_id", "所属连接池不能为空")
	}
	if b.ConnectionID == "" {
		return NewValidationError("connection_id", "连接 ID 不能为空")
	}
	if b.ClientID == "" {
		return NewValidationError("client_id", "客户端 ID 不能为空")
	}
	if b.Status == "" {
		b.Status = BorrowActive
	}
	if b.Status != BorrowActive && b.Status != BorrowReturned && b.Status != BorrowTimeout {
		return NewValidationError("status", "租借状态不合法")
	}
	return nil
}

type BorrowRecordFilter struct {
	PoolID   string
	Status   string
	ClientID string
}

func (f BorrowRecordFilter) Match(b *BorrowRecord) bool {
	if f.PoolID != "" && b.PoolID != f.PoolID {
		return false
	}
	if f.Status != "" && b.Status != f.Status {
		return false
	}
	if f.ClientID != "" && b.ClientID != f.ClientID {
		return false
	}
	return true
}
