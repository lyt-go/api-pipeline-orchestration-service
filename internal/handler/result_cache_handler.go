package handler

import (
	"net/http"

	"apiorchestration/internal/model"
	"apiorchestration/pkg/httpx"
)

func (s *Server) registerResultCacheRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/caches", s.createCache)
	mux.HandleFunc("GET /api/caches", s.listCaches)
	mux.HandleFunc("GET /api/caches/{id}", s.getCache)
	mux.HandleFunc("DELETE /api/caches/{id}", s.deleteCache)
}

type cacheRequest struct {
	PipelineID string `json:"pipeline_id"`
	CacheKey   string `json:"cache_key"`
	Result     string `json:"result"`
}

func (s *Server) createCache(w http.ResponseWriter, r *http.Request) {
	var req cacheRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateResultCache(model.ResultCache{
		PipelineID: req.PipelineID, CacheKey: req.CacheKey, Result: req.Result,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCaches(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ResultCacheFilter{
		PipelineID: r.URL.Query().Get("pipeline_id"),
		CacheKey:   r.URL.Query().Get("cache_key"),
	}
	items, total, err := s.svc.ListResultCaches(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCache(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetResultCache(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCache(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteResultCache(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
