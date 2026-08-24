package model

import (
	"strings"
	"time"
)

const (
	GroupActive   = "active"
	GroupInactive = "inactive"
)

type Group struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Members     string    `json:"members"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (g *Group) Validate() error {
	g.Name = strings.TrimSpace(g.Name)
	g.Status = strings.TrimSpace(g.Status)
	if g.Name == "" {
		return NewValidationError("name", "分组名称不能为空")
	}
	if g.Status == "" {
		g.Status = GroupActive
	}
	if g.Status != GroupActive && g.Status != GroupInactive {
		return NewValidationError("status", "分组状态不合法")
	}
	return nil
}

func (g *Group) MemberList() []string {
	var list []string
	for _, m := range strings.Split(g.Members, ",") {
		m = strings.TrimSpace(m)
		if m != "" {
			list = append(list, m)
		}
	}
	return list
}

func (g *Group) HasMember(member string) bool {
	member = strings.TrimSpace(member)
	for _, m := range g.MemberList() {
		if m == member {
			return true
		}
	}
	return false
}

func (g *Group) AddMember(member string) {
	member = strings.TrimSpace(member)
	if member == "" || g.HasMember(member) {
		return
	}
	if g.Members == "" {
		g.Members = member
	} else {
		g.Members = g.Members + "," + member
	}
}

func (g *Group) RemoveMember(member string) {
	member = strings.TrimSpace(member)
	list := g.MemberList()
	var out []string
	for _, m := range list {
		if m != member {
			out = append(out, m)
		}
	}
	g.Members = strings.Join(out, ",")
}

type GroupFilter struct {
	Status  string
	Keyword string
}

func (gf GroupFilter) Match(g *Group) bool {
	if gf.Status != "" && g.Status != gf.Status {
		return false
	}
	if gf.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(gf.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(g.Name), k) {
			return false
		}
	}
	return true
}
