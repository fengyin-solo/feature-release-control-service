package handler

import (
	"net/http"

	"featureflag/internal/model"
	"featureflag/pkg/httpx"
)

func (s *Server) registerEvaluationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/evaluations", s.createEvaluation)
	mux.HandleFunc("GET /api/evaluations", s.listEvaluations)
	mux.HandleFunc("GET /api/evaluations/{id}", s.getEvaluation)
	mux.HandleFunc("POST /api/evaluate", s.evaluate)
	mux.HandleFunc("POST /api/evaluate-by-key", s.evaluateByKey)
}

type createEvaluationRequest struct {
	FlagID    string `json:"flag_id"`
	TargetKey string `json:"target_key"`
	Matched   bool   `json:"matched"`
	Result    string `json:"result"`
	RuleID    string `json:"rule_id"`
}

func (s *Server) createEvaluation(w http.ResponseWriter, r *http.Request) {
	var req createEvaluationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	eval, err := s.svc.CreateEvaluation(model.Evaluation{FlagID: req.FlagID, TargetKey: req.TargetKey, Matched: req.Matched, Result: req.Result, RuleID: req.RuleID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, eval)
}

func (s *Server) listEvaluations(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	matchedStr := r.URL.Query().Get("matched")
	var matchedPtr *bool
	if matchedStr != "" {
		v := matchedStr == "true"
		matchedPtr = &v
	}
	filter := model.EvaluationFilter{
		FlagID:    r.URL.Query().Get("flag_id"),
		Matched:   matchedPtr,
		TargetKey: r.URL.Query().Get("target_key"),
	}
	items, total, err := s.svc.ListEvaluations(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getEvaluation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	eval, err := s.svc.GetEvaluation(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, eval)
}

type evaluateRequest struct {
	FlagID    string `json:"flag_id"`
	TargetKey string `json:"target_key"`
}

func (s *Server) evaluate(w http.ResponseWriter, r *http.Request) {
	var req evaluateRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	res, err := s.svc.Evaluate(req.FlagID, req.TargetKey)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, res)
}

type evaluateByKeyRequest struct {
	Key       string `json:"key"`
	TargetKey string `json:"target_key"`
}

func (s *Server) evaluateByKey(w http.ResponseWriter, r *http.Request) {
	var req evaluateByKeyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	res, err := s.svc.EvaluateFlagByKey(req.Key, req.TargetKey)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, res)
}
