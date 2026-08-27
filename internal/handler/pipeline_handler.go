package handler

import (
	"net/http"

	"apiorchestration/internal/model"
	"apiorchestration/pkg/httpx"
)

func (s *Server) registerPipelineRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pipelines", s.createPipeline)
	mux.HandleFunc("GET /api/pipelines", s.listPipelines)
	mux.HandleFunc("GET /api/pipelines/{id}", s.getPipeline)
	mux.HandleFunc("PUT /api/pipelines/{id}", s.updatePipeline)
	mux.HandleFunc("POST /api/pipelines/{id}/transition", s.transitionPipeline)
	mux.HandleFunc("DELETE /api/pipelines/{id}", s.deletePipeline)
}

type pipelineRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) createPipeline(w http.ResponseWriter, r *http.Request) {
	var req pipelineRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePipeline(model.Pipeline{Name: req.Name, Description: req.Description})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPipelines(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PipelineFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListPipelines(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPipeline(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetPipeline(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updatePipeline(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req pipelineRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePipeline(id, model.Pipeline{Name: req.Name, Description: req.Description})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

type transitionPipelineRequest struct {
	To string `json:"to"`
}

func (s *Server) transitionPipeline(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionPipelineRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.TransitionPipeline(id, req.To)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePipeline(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePipeline(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
