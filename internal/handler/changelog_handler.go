package handler

import (
	"net/http"

	"featureflag/internal/model"
	"featureflag/pkg/httpx"
)

func (s *Server) registerChangeLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/changelogs", s.createChangeLog)
	mux.HandleFunc("GET /api/changelogs", s.listChangeLogs)
	mux.HandleFunc("GET /api/changelogs/{id}", s.getChangeLog)
}

type createChangeLogRequest struct {
	FlagID   string `json:"flag_id"`
	Action   string `json:"action"`
	Before   string `json:"before"`
	After    string `json:"after"`
	Operator string `json:"operator"`
	Reason   string `json:"reason"`
}

func (s *Server) createChangeLog(w http.ResponseWriter, r *http.Request) {
	var req createChangeLogRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateChangeLog(model.ChangeLog{FlagID: req.FlagID, Action: req.Action, Before: req.Before, After: req.After, Operator: req.Operator, Reason: req.Reason})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listChangeLogs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ChangeLogFilter{
		FlagID:   r.URL.Query().Get("flag_id"),
		Action:   r.URL.Query().Get("action"),
		Operator: r.URL.Query().Get("operator"),
	}
	items, total, err := s.svc.ListChangeLogs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getChangeLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetChangeLog(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}
