package model

import (
	"strings"
	"time"
)

type Evaluation struct {
	ID          string    `json:"id"`
	FlagID      string    `json:"flag_id"`
	TargetKey   string    `json:"target_key"`
	Matched     bool      `json:"matched"`
	Result      string    `json:"result"`
	RuleID      string    `json:"rule_id,omitempty"`
	EvaluatedAt time.Time `json:"evaluated_at"`
	CreatedAt   time.Time `json:"created_at"`
}

func (e *Evaluation) Validate() error {
	e.FlagID = strings.TrimSpace(e.FlagID)
	e.TargetKey = strings.TrimSpace(e.TargetKey)
	if e.FlagID == "" {
		return NewValidationError("flag_id", "所属开关 ID 不能为空")
	}
	if e.TargetKey == "" {
		return NewValidationError("target_key", "目标标识不能为空")
	}
	return nil
}

type EvaluationFilter struct {
	FlagID    string
	Matched   *bool
	TargetKey string
}

func (ef EvaluationFilter) Match(e *Evaluation) bool {
	if ef.FlagID != "" && e.FlagID != ef.FlagID {
		return false
	}
	if ef.Matched != nil && e.Matched != *ef.Matched {
		return false
	}
	if ef.TargetKey != "" && e.TargetKey != ef.TargetKey {
		return false
	}
	return true
}
