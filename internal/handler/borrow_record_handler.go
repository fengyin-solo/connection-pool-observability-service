package handler

import (
	"net/http"

	"connpool/internal/model"
	"connpool/pkg/httpx"
)

func (s *Server) registerBorrowRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/borrow-records", s.createBorrowRecord)
	mux.HandleFunc("GET /api/borrow-records", s.listBorrowRecords)
	mux.HandleFunc("GET /api/borrow-records/{id}", s.getBorrowRecord)
	mux.HandleFunc("PUT /api/borrow-records/{id}", s.updateBorrowRecord)
	mux.HandleFunc("DELETE /api/borrow-records/{id}", s.deleteBorrowRecord)
	mux.HandleFunc("POST /api/borrow-records/batch-delete", s.batchDeleteBorrowRecords)
	mux.HandleFunc("POST /api/borrow-records/borrow", s.borrowConnection)
	mux.HandleFunc("POST /api/borrow-records/{id}/return", s.returnConnection)
}

type createBorrowRecordRequest struct {
	PoolID       string `json:"pool_id"`
	ConnectionID string `json:"connection_id"`
	ClientID     string `json:"client_id"`
}

func (s *Server) createBorrowRecord(w http.ResponseWriter, r *http.Request) {
	var req createBorrowRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	br, err := s.svc.CreateBorrowRecord(model.BorrowRecord{
		PoolID:       req.PoolID,
		ConnectionID: req.ConnectionID,
		ClientID:     req.ClientID,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, br)
}

func (s *Server) listBorrowRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.BorrowRecordFilter{
		PoolID:   r.URL.Query().Get("pool_id"),
		Status:   r.URL.Query().Get("status"),
		ClientID: r.URL.Query().Get("client_id"),
	}
	items, total, err := s.svc.ListBorrowRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getBorrowRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	br, err := s.svc.GetBorrowRecord(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, br)
}

type updateBorrowRecordRequest struct {
	Status     string `json:"status,omitempty"`
	ReturnedAt string `json:"returned_at,omitempty"`
	DurationMs int64  `json:"duration_ms,omitempty"`
}

func (s *Server) updateBorrowRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateBorrowRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	br, err := s.svc.UpdateBorrowRecord(id, model.BorrowRecord{
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, br)
}

func (s *Server) deleteBorrowRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteBorrowRecord(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type batchDeleteBorrowRecordsRequest struct {
	IDs []string `json:"ids"`
}

func (s *Server) batchDeleteBorrowRecords(w http.ResponseWriter, r *http.Request) {
	var req batchDeleteBorrowRecordsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.BatchDeleteBorrowRecord(req.IDs); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type borrowConnectionRequest struct {
	PoolID   string `json:"pool_id"`
	ClientID string `json:"client_id"`
}

func (s *Server) borrowConnection(w http.ResponseWriter, r *http.Request) {
	var req borrowConnectionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	br, err := s.svc.BorrowConnection(req.PoolID, req.ClientID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, br)
}

func (s *Server) returnConnection(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	br, err := s.svc.ReturnConnection(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, br)
}
