package handler

import (
	"net/http"

	"apiorchestration/internal/model"
	"apiorchestration/pkg/httpx"
)

func (s *Server) registerInvocationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/invocations", s.listInvocations)
	mux.HandleFunc("GET /api/invocations/{id}", s.getInvocation)
	mux.HandleFunc("DELETE /api/invocations/{id}", s.deleteInvocation)
}

func (s *Server) listInvocations(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.InvocationFilter{
		PipelineID: r.URL.Query().Get("pipeline_id"),
		Status:     r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListInvocations(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getInvocation(w http.ResponseWriter, r *http.Request) {
	i, err := s.svc.GetInvocation(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, i)
}

func (s *Server) deleteInvocation(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteInvocation(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
