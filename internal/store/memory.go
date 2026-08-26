package store

import (
	"sync"

	"connpool/internal/model"
)

type MemoryStore struct {
	mu            sync.RWMutex
	pools         map[string]*model.Pool
	connections   map[string]*model.Connection
	borrowRecords map[string]*model.BorrowRecord
	waitEvents    map[string]*model.WaitEvent
	poolMetrics   map[string]*model.PoolMetric
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		pools:         make(map[string]*model.Pool),
		connections:   make(map[string]*model.Connection),
		borrowRecords: make(map[string]*model.BorrowRecord),
		waitEvents:    make(map[string]*model.WaitEvent),
		poolMetrics:   make(map[string]*model.PoolMetric),
	}
}

var _ Store = (*MemoryStore)(nil)
