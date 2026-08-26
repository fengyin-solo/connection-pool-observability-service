package handler

import (
	"net/http"

	"connpool/internal/model"
	"connpool/pkg/httpx"
)

func (s *Server) registerPoolRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pools", s.createPool)
	mux.HandleFunc("GET /api/pools", s.listPools)
	mux.HandleFunc("GET /api/pools/{id}", s.getPool)
	mux.HandleFunc("PUT /api/pools/{id}", s.updatePool)
	mux.HandleFunc("DELETE /api/pools/{id}", s.deletePool)
}

type createPoolRequest struct {
	Name          string `json:"name"`
	MaxSize       int    `json:"max_size"`
	MinIdle       int    `json:"min_idle"`
	MaxIdle       int    `json:"max_idle"`
	IdleTimeoutMs int    `json:"idle_timeout_ms"`
	MaxWaitMs     int    `json:"max_wait_ms"`
}

func (s *Server) createPool(w http.ResponseWriter, r *http.Request) {
	var req createPoolRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePool(model.Pool{
		Name:          req.Name,
		MaxSize:       req.MaxSize,
		MinIdle:       req.MinIdle,
		MaxIdle:       req.MaxIdle,
		IdleTimeoutMs: req.IdleTimeoutMs,
		MaxWaitMs:     req.MaxWaitMs,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPools(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PoolFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListPools(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPool(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := s.svc.GetPool(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type updatePoolRequest struct {
	Name          string `json:"name,omitempty"`
	MaxSize       int    `json:"max_size,omitempty"`
	MinIdle       int    `json:"min_idle,omitempty"`
	MaxIdle       int    `json:"max_idle,omitempty"`
	IdleTimeoutMs int    `json:"idle_timeout_ms,omitempty"`
	MaxWaitMs     int    `json:"max_wait_ms,omitempty"`
	Status        string `json:"status,omitempty"`
}

func (s *Server) updatePool(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updatePoolRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePool(id, model.Pool{
		Name:          req.Name,
		MaxSize:       req.MaxSize,
		MinIdle:       req.MinIdle,
		MaxIdle:       req.MaxIdle,
		IdleTimeoutMs: req.IdleTimeoutMs,
		MaxWaitMs:     req.MaxWaitMs,
		Status:        req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePool(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeletePool(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
