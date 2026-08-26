package retrystate

import "sync"

// State 表示某次连接探测操作的中间状态。
// Version 是单调递增的版本号：每次推进状态（例如重试）时递增，
// 用于识别并丢弃来自更早一轮探测的过期回调。
type State struct {
	Version int
	Status  string
}

type Store struct {
	mu    sync.RWMutex
	items map[string]State
}

func New() *Store { return &Store{items: make(map[string]State)} }

// Update 写入状态。若传入 state 的 Version 严格小于已存储的 Version，
// 说明这是一份来自更早一轮探测的过期回调，直接丢弃，避免它覆盖较新的状态
// （例如重试已成功后，第一轮晚到的回调把状态改回 running）。
func (s *Store) Update(id string, state State) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, ok := s.items[id]; ok && state.Version < cur.Version {
		return
	}
	s.items[id] = state
}

func (s *Store) Get(id string) State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.items[id]
}
