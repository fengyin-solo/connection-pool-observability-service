package handler

import (
	"net/http"

	"connpool/internal/model"
	"connpool/pkg/httpx"
)

func (s *Server) registerPoolMetricRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pool-metrics", s.createPoolMetric)
	mux.HandleFunc("GET /api/pool-metrics", s.listPoolMetrics)
	mux.HandleFunc("GET /api/pool-metrics/{id}", s.getPoolMetric)
	mux.HandleFunc("DELETE /api/pool-metrics/{id}", s.deletePoolMetric)
}

type createPoolMetricRequest struct {
	PoolID        string `json:"pool_id"`
	ActiveCount   int    `json:"active_count"`
	IdleCount     int    `json:"idle_count"`
	TotalBorrows  int64  `json:"total_borrows"`
	TotalTimeouts int64  `json:"total_timeouts"`
	AvgWaitMs     int64  `json:"avg_wait_ms"`
}

func (s *Server) createPoolMetric(w http.ResponseWriter, r *http.Request) {
	var req createPoolMetricRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	m, err := s.svc.CreatePoolMetric(model.PoolMetric{
		PoolID:        req.PoolID,
		ActiveCount:   req.ActiveCount,
		IdleCount:     req.IdleCount,
		TotalBorrows:  req.TotalBorrows,
		TotalTimeouts: req.TotalTimeouts,
		AvgWaitMs:     req.AvgWaitMs,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, m)
}

func (s *Server) listPoolMetrics(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PoolMetricFilter{
		PoolID: r.URL.Query().Get("pool_id"),
	}
	items, total, err := s.svc.ListPoolMetrics(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPoolMetric(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	m, err := s.svc.GetPoolMetric(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, m)
}

func (s *Server) deletePoolMetric(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeletePoolMetric(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
