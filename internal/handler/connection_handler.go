package handler

import (
	"net/http"

	"connpool/internal/model"
	"connpool/pkg/httpx"
)

func (s *Server) registerConnectionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/connections", s.createConnection)
	mux.HandleFunc("GET /api/connections", s.listConnections)
	mux.HandleFunc("GET /api/connections/{id}", s.getConnection)
	mux.HandleFunc("PUT /api/connections/{id}", s.updateConnection)
	mux.HandleFunc("DELETE /api/connections/{id}", s.deleteConnection)
	mux.HandleFunc("POST /api/connections/batch", s.batchCreateConnections)
	mux.HandleFunc("POST /api/connections/batch-close", s.batchCloseConnections)
}

type createConnectionRequest struct {
	PoolID string `json:"pool_id"`
	Addr   string `json:"addr"`
}

func (s *Server) createConnection(w http.ResponseWriter, r *http.Request) {
	var req createConnectionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateConnection(model.Connection{
		PoolID: req.PoolID,
		Addr:   req.Addr,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listConnections(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ConnectionFilter{
		PoolID: r.URL.Query().Get("pool_id"),
		Status: r.URL.Query().Get("status"),
		Addr:   r.URL.Query().Get("addr"),
	}
	items, total, err := s.svc.ListConnections(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getConnection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetConnection(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateConnectionRequest struct {
	Addr   string `json:"addr,omitempty"`
	Status string `json:"status,omitempty"`
}

func (s *Server) updateConnection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateConnectionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateConnection(id, model.Connection{
		Addr:   req.Addr,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteConnection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteConnection(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type batchCreateConnectionsRequest struct {
	PoolID string   `json:"pool_id"`
	Addrs  []string `json:"addrs"`
}

func (s *Server) batchCreateConnections(w http.ResponseWriter, r *http.Request) {
	var req batchCreateConnectionsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	items, err := s.svc.BatchCreateConnections(req.PoolID, req.Addrs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, items)
}

type batchCloseConnectionsRequest struct {
	PoolID string `json:"pool_id"`
}

func (s *Server) batchCloseConnections(w http.ResponseWriter, r *http.Request) {
	var req batchCloseConnectionsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.BatchCloseConnectionsByPool(req.PoolID); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
