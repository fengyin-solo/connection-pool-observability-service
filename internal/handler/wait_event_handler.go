package handler

import (
	"net/http"

	"connpool/internal/model"
	"connpool/pkg/httpx"
)

func (s *Server) registerWaitEventRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/wait-events", s.createWaitEvent)
	mux.HandleFunc("GET /api/wait-events", s.listWaitEvents)
	mux.HandleFunc("GET /api/wait-events/{id}", s.getWaitEvent)
	mux.HandleFunc("DELETE /api/wait-events/{id}", s.deleteWaitEvent)
}

type createWaitEventRequest struct {
	PoolID    string `json:"pool_id"`
	ClientID  string `json:"client_id"`
	EventType string `json:"event_type"`
	Message   string `json:"message"`
}

func (s *Server) createWaitEvent(w http.ResponseWriter, r *http.Request) {
	var req createWaitEventRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	we, err := s.svc.CreateWaitEvent(model.WaitEvent{
		PoolID:    req.PoolID,
		ClientID:  req.ClientID,
		EventType: req.EventType,
		Message:   req.Message,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, we)
}

func (s *Server) listWaitEvents(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.WaitEventFilter{
		PoolID:    r.URL.Query().Get("pool_id"),
		ClientID:  r.URL.Query().Get("client_id"),
		EventType: r.URL.Query().Get("event_type"),
	}
	items, total, err := s.svc.ListWaitEvents(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getWaitEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	we, err := s.svc.GetWaitEvent(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, we)
}

func (s *Server) deleteWaitEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteWaitEvent(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
