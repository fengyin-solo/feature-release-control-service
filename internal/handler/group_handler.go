package handler

import (
	"net/http"

	"featureflag/internal/model"
	"featureflag/pkg/httpx"
)

func (s *Server) registerGroupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/groups", s.createGroup)
	mux.HandleFunc("GET /api/groups", s.listGroups)
	mux.HandleFunc("GET /api/groups/{id}", s.getGroup)
	mux.HandleFunc("PUT /api/groups/{id}", s.updateGroup)
	mux.HandleFunc("DELETE /api/groups/{id}", s.deleteGroup)
	mux.HandleFunc("POST /api/groups/{id}/members", s.addGroupMember)
	mux.HandleFunc("DELETE /api/groups/{id}/members/{member}", s.removeGroupMember)
}

type createGroupRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Members     string `json:"members"`
	Status      string `json:"status"`
}

func (s *Server) createGroup(w http.ResponseWriter, r *http.Request) {
	var req createGroupRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	g, err := s.svc.CreateGroup(model.Group{Name: req.Name, Description: req.Description, Members: req.Members, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, g)
}

func (s *Server) listGroups(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.GroupFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListGroups(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	g, err := s.svc.GetGroup(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, g)
}

type updateGroupRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s *Server) updateGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateGroupRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	g, err := s.svc.UpdateGroup(id, model.Group{Name: req.Name, Description: req.Description, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, g)
}

func (s *Server) deleteGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteGroup(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type addMemberRequest struct {
	Member string `json:"member"`
}

func (s *Server) addGroupMember(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req addMemberRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	g, err := s.svc.AddGroupMember(id, req.Member)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, g)
}

func (s *Server) removeGroupMember(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	member := r.PathValue("member")
	g, err := s.svc.RemoveGroupMember(id, member)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, g)
}
