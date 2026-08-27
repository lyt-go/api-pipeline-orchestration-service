package handler

import (
	"net/http"

	"apiorchestration/internal/model"
	"apiorchestration/pkg/httpx"
)

func (s *Server) registerStepRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/steps", s.createStep)
	mux.HandleFunc("GET /api/steps", s.listSteps)
	mux.HandleFunc("GET /api/steps/{id}", s.getStep)
	mux.HandleFunc("PUT /api/steps/{id}", s.updateStep)
	mux.HandleFunc("DELETE /api/steps/{id}", s.deleteStep)
}

type stepRequest struct {
	PipelineID string `json:"pipeline_id"`
	ServiceID  string `json:"service_id"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	Order      int    `json:"order"`
	Condition  string `json:"condition"`
}

func (s *Server) createStep(w http.ResponseWriter, r *http.Request) {
	var req stepRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	st, err := s.svc.CreateStep(model.Step{
		PipelineID: req.PipelineID, ServiceID: req.ServiceID, Method: req.Method,
		Path: req.Path, Order: req.Order, Condition: req.Condition,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, st)
}

func (s *Server) listSteps(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 50, s.maxPageSize())
	filter := model.StepFilter{
		PipelineID: r.URL.Query().Get("pipeline_id"),
		ServiceID:  r.URL.Query().Get("service_id"),
		Method:     r.URL.Query().Get("method"),
	}
	items, total, err := s.svc.ListSteps(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getStep(w http.ResponseWriter, r *http.Request) {
	st, err := s.svc.GetStep(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, st)
}

func (s *Server) updateStep(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req stepRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	st, err := s.svc.UpdateStep(id, model.Step{
		ServiceID: req.ServiceID, Method: req.Method, Path: req.Path, Order: req.Order, Condition: req.Condition,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, st)
}

func (s *Server) deleteStep(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteStep(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
