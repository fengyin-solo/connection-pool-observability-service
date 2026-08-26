package model

import (
	"strings"
	"time"
)

const (
	EventAcquire   = "acquire"
	EventRelease   = "release"
	EventTimeout   = "timeout"
	EventExhausted = "exhausted"
)

type WaitEvent struct {
	ID         string    `json:"id"`
	PoolID     string    `json:"pool_id"`
	ClientID   string    `json:"client_id"`
	EventType  string    `json:"event_type"`
	Message    string    `json:"message"`
	OccurredAt time.Time `json:"occurred_at"`
}

func (w *WaitEvent) Validate() error {
	w.ClientID = strings.TrimSpace(w.ClientID)
	w.Message = strings.TrimSpace(w.Message)
	if w.PoolID == "" {
		return NewValidationError("pool_id", "所属连接池不能为空")
	}
	if w.ClientID == "" {
		return NewValidationError("client_id", "客户端 ID 不能为空")
	}
	if w.EventType == "" {
		return NewValidationError("event_type", "事件类型不能为空")
	}
	if w.EventType != EventAcquire && w.EventType != EventRelease && w.EventType != EventTimeout && w.EventType != EventExhausted {
		return NewValidationError("event_type", "事件类型不合法")
	}
	return nil
}

type WaitEventFilter struct {
	PoolID    string
	ClientID  string
	EventType string
}

func (f WaitEventFilter) Match(w *WaitEvent) bool {
	if f.PoolID != "" && w.PoolID != f.PoolID {
		return false
	}
	if f.ClientID != "" && w.ClientID != f.ClientID {
		return false
	}
	if f.EventType != "" && w.EventType != f.EventType {
		return false
	}
	return true
}
