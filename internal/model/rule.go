package model

import (
	"strings"
	"time"
)

const (
	RuleActive   = "active"
	RuleInactive = "inactive"
)

const (
	RuleOpEq    = "eq"
	RuleOpNe    = "ne"
	RuleOpIn    = "in"
	RuleOpNotIn = "notin"
	RuleOpGte   = "gte"
	RuleOpLte   = "lte"
)

const (
	RuleTargetPercentage = "percentage"
	RuleTargetUser       = "user"
	RuleTargetGroup      = "group"
)

type Rule struct {
	ID          string    `json:"id"`
	FlagID      string    `json:"flag_id"`
	Name        string    `json:"name"`
	Operator    string    `json:"operator"`
	TargetType  string    `json:"target_type"`
	TargetValue string    `json:"target_value"`
	Priority    int       `json:"priority"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r *Rule) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Operator = strings.TrimSpace(r.Operator)
	r.TargetType = strings.TrimSpace(r.TargetType)
	r.Status = strings.TrimSpace(r.Status)
	if r.FlagID == "" {
		return NewValidationError("flag_id", "所属开关 ID 不能为空")
	}
	if r.Name == "" {
		return NewValidationError("name", "规则名称不能为空")
	}
	if r.Operator == "" {
		return NewValidationError("operator", "操作符不能为空")
	}
	validOps := map[string]bool{RuleOpEq: true, RuleOpNe: true, RuleOpIn: true, RuleOpNotIn: true, RuleOpGte: true, RuleOpLte: true}
	if !validOps[r.Operator] {
		return NewValidationError("operator", "操作符不合法")
	}
	if r.TargetType == "" {
		r.TargetType = RuleTargetUser
	}
	validTypes := map[string]bool{RuleTargetPercentage: true, RuleTargetUser: true, RuleTargetGroup: true}
	if !validTypes[r.TargetType] {
		return NewValidationError("target_type", "目标类型不合法")
	}
	if r.Status == "" {
		r.Status = RuleActive
	}
	if r.Status != RuleActive && r.Status != RuleInactive {
		return NewValidationError("status", "规则状态不合法")
	}
	return nil
}

type RuleFilter struct {
	FlagID   string
	Operator string
	Status   string
}

func (rf RuleFilter) Match(r *Rule) bool {
	if rf.FlagID != "" && r.FlagID != rf.FlagID {
		return false
	}
	if rf.Operator != "" && r.Operator != rf.Operator {
		return false
	}
	if rf.Status != "" && r.Status != rf.Status {
		return false
	}
	return true
}
