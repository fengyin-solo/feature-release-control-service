package handler

import (
	"net/http"
	"strconv"

	"featureflag/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", s.statsOverview)
	mux.HandleFunc("GET /api/stats/changes-recent", s.statsChangesRecent)
	mux.HandleFunc("GET /api/stats/flag-evaluations", s.statsFlagEvaluations)
}

func (s *Server) statsOverview(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.OverviewStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) statsChangesRecent(w http.ResponseWriter, r *http.Request) {
	n := 10
	if v := r.URL.Query().Get("n"); v != "" {
		if iv, err := strconv.Atoi(v); err == nil && iv > 0 {
			n = iv
		}
	}
	items, err := s.svc.ChangesRecent(n)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}

func (s *Server) statsFlagEvaluations(w http.ResponseWriter, r *http.Request) {
	items, err := s.svc.FlagEvalSummaries()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}
