// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"connpool/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

type Store interface {
	CreatePool(p *model.Pool) error
	GetPool(id string) (*model.Pool, error)
	GetPoolByName(name string) (*model.Pool, error)
	ListPools() []*model.Pool
	UpdatePool(p *model.Pool) error
	DeletePool(id string) error

	CreateConnection(c *model.Connection) error
	GetConnection(id string) (*model.Connection, error)
	ListConnections() []*model.Connection
	UpdateConnection(c *model.Connection) error
	DeleteConnection(id string) error
	DeleteConnectionsByPool(poolID string) error

	CreateBorrowRecord(br *model.BorrowRecord) error
	GetBorrowRecord(id string) (*model.BorrowRecord, error)
	ListBorrowRecords() []*model.BorrowRecord
	UpdateBorrowRecord(br *model.BorrowRecord) error
	DeleteBorrowRecord(id string) error
	DeleteBorrowRecordsByIDs(ids []string) error

	CreateWaitEvent(e *model.WaitEvent) error
	GetWaitEvent(id string) (*model.WaitEvent, error)
	ListWaitEvents() []*model.WaitEvent
	DeleteWaitEvent(id string) error

	CreatePoolMetric(m *model.PoolMetric) error
	GetPoolMetric(id string) (*model.PoolMetric, error)
	ListPoolMetrics() []*model.PoolMetric
	DeletePoolMetric(id string) error
}
