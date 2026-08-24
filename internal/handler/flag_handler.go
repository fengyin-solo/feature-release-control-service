package handler

import (
	"net/http"

	"featureflag/internal/model"
	"featureflag/pkg/httpx"
)

func (s *Server) registerFlagRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/flags", s.createFlag)
	mux.HandleFunc("GET /api/flags", s.listFlags)
	mux.HandleFunc("GET /api/flags/{id}", s.getFlag)
	mux.HandleFunc("PUT /api/flags/{id}", s.updateFlag)
	mux.HandleFunc("DELETE /api/flags/{id}", s.deleteFlag)
	mux.HandleFunc("POST /api/flags/{id}/toggle", s.toggleFlag)
	mux.HandleFunc("POST /api/flags/{id}/archive", s.archiveFlag)
}

type createFlagRequest struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	ValueType    string `json:"value_type"`
	DefaultValue string `json:"default_value"`
	Status       string `json:"status"`
}

func (s *Server) createFlag(w http.ResponseWriter, r *http.Request) {
	var req createFlagRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	f, err := s.svc.CreateFlag(model.Flag{Key: req.Key, Name: req.Name, Description: req.Description, ValueType: req.ValueType, DefaultValue: req.DefaultValue, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, f)
}

func (s *Server) listFlags(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.FlagFilter{
		ValueType: r.URL.Query().Get("value_type"),
		Status:    r.URL.Query().Get("status"),
		Keyword:   r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListFlags(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getFlag(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	f, err := s.svc.GetFlag(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, f)
}

type updateFlagRequest struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ValueType    string `json:"value_type"`
	DefaultValue string `json:"default_value"`
}

func (s *Server) updateFlag(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateFlagRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	f, err := s.svc.UpdateFlag(id, model.Flag{Name: req.Name, Description: req.Description, ValueType: req.ValueType, DefaultValue: req.DefaultValue})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, f)
}

func (s *Server) deleteFlag(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteFlag(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) toggleFlag(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	f, err := s.svc.ToggleFlagStatus(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, f)
}

func (s *Server) archiveFlag(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	f, err := s.svc.ArchiveFlag(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, f)
}
