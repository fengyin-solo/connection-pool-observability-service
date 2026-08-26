package service

import (
	"sort"

	"connpool/internal/model"
)

type PoolStatusGroup struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type ConnStatusGroup struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type TopPool struct {
	PoolID       string `json:"pool_id"`
	PoolName     string `json:"pool_name"`
	TotalBorrows int64  `json:"total_borrows"`
}

type OverviewStats struct {
	PoolGroups       []PoolStatusGroup `json:"pool_groups"`
	ConnGroups       []ConnStatusGroup `json:"conn_groups"`
	TotalBorrows     int64             `json:"total_borrows"`
	TotalTimeouts    int64             `json:"total_timeouts"`
	AvgWaitMs        int64             `json:"avg_wait_ms"`
	TopPools         []TopPool         `json:"top_pools"`
	TotalPools       int               `json:"total_pools"`
	TotalConnections int               `json:"total_connections"`
}

func (s *Service) GetOverviewStats() (*OverviewStats, error) {
	pools := s.store.ListPools()
	conns := s.store.ListConnections()
	metrics := s.store.ListPoolMetrics()
	records := s.store.ListBorrowRecords()

	poolGroups := make(map[string]int)
	for _, p := range pools {
		poolGroups[p.Status]++
	}
	pg := make([]PoolStatusGroup, 0, len(poolGroups))
	for st, c := range poolGroups {
		pg = append(pg, PoolStatusGroup{Status: st, Count: c})
	}

	connGroups := make(map[string]int)
	for _, c := range conns {
		connGroups[c.Status]++
	}
	cg := make([]ConnStatusGroup, 0, len(connGroups))
	for st, c := range connGroups {
		cg = append(cg, ConnStatusGroup{Status: st, Count: c})
	}

	var totalBorrows int64
	var totalTimeouts int64
	var totalWaitMs int64
	var waitCount int64
	poolBorrowMap := make(map[string]int64)

	for _, m := range metrics {
		totalBorrows += m.TotalBorrows
		totalTimeouts += m.TotalTimeouts
		if m.AvgWaitMs > 0 {
			totalWaitMs += m.AvgWaitMs
			waitCount++
		}
		poolBorrowMap[m.PoolID] += m.TotalBorrows
	}

	for _, r := range records {
		if r.Status == model.BorrowReturned || r.Status == model.BorrowActive {
			poolBorrowMap[r.PoolID]++
		}
	}

	var avgWait int64
	if waitCount > 0 {
		avgWait = totalWaitMs / waitCount
	}

	top := make([]TopPool, 0, len(poolBorrowMap))
	for pid, bc := range poolBorrowMap {
		name := ""
		if p, err := s.store.GetPool(pid); err == nil {
			name = p.Name
		}
		top = append(top, TopPool{PoolID: pid, PoolName: name, TotalBorrows: bc})
	}
	sort.Slice(top, func(i, j int) bool {
		return top[i].TotalBorrows > top[j].TotalBorrows
	})
	if len(top) > 5 {
		top = top[:5]
	}

	return &OverviewStats{
		PoolGroups:       pg,
		ConnGroups:       cg,
		TotalBorrows:     totalBorrows,
		TotalTimeouts:    totalTimeouts,
		AvgWaitMs:        avgWait,
		TopPools:         top,
		TotalPools:       len(pools),
		TotalConnections: len(conns),
	}, nil
}
