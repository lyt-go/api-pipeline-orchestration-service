package handler

import (
	"net/http"

	"apiorchestration/pkg/httpx"
)

func (s *Server) registerExecuteRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pipelines/{id}/execute", s.executePipeline)
}

func (s *Server) executePipeline(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, err := s.svc.Execute(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, res)
}
