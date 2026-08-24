package handler

import (
	"net/http"

	"featureflag/internal/model"
	"featureflag/pkg/httpx"
)

func (s *Server) registerRuleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/rules", s.createRule)
	mux.HandleFunc("GET /api/rules", s.listRules)
	mux.HandleFunc("GET /api/rules/{id}", s.getRule)
	mux.HandleFunc("PUT /api/rules/{id}", s.updateRule)
	mux.HandleFunc("DELETE /api/rules/{id}", s.deleteRule)
}

type createRuleRequest struct {
	FlagID      string `json:"flag_id"`
	Name        string `json:"name"`
	Operator    string `json:"operator"`
	TargetType  string `json:"target_type"`
	TargetValue string `json:"target_value"`
	Priority    int    `json:"priority"`
	Status      string `json:"status"`
}

func (s *Server) createRule(w http.ResponseWriter, r *http.Request) {
	var req createRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rule, err := s.svc.CreateRule(model.Rule{FlagID: req.FlagID, Name: req.Name, Operator: req.Operator, TargetType: req.TargetType, TargetValue: req.TargetValue, Priority: req.Priority, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, rule)
}

func (s *Server) listRules(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RuleFilter{
		FlagID:   r.URL.Query().Get("flag_id"),
		Operator: r.URL.Query().Get("operator"),
		Status:   r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListRules(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rule, err := s.svc.GetRule(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rule)
}

type updateRuleRequest struct {
	FlagID      string `json:"flag_id"`
	Name        string `json:"name"`
	Operator    string `json:"operator"`
	TargetType  string `json:"target_type"`
	TargetValue string `json:"target_value"`
	Priority    int    `json:"priority"`
	Status      string `json:"status"`
}

func (s *Server) updateRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rule, err := s.svc.UpdateRule(id, model.Rule{FlagID: req.FlagID, Name: req.Name, Operator: req.Operator, TargetType: req.TargetType, TargetValue: req.TargetValue, Priority: req.Priority, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rule)
}

func (s *Server) deleteRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteRule(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
