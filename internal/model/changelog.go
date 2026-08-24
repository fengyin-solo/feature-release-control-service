package model

import (
	"strings"
	"time"
)

const (
	ChangeLogCreate  = "create"
	ChangeLogUpdate  = "update"
	ChangeLogToggle  = "toggle"
	ChangeLogArchive = "archive"
	ChangeLogDelete  = "delete"
)

type ChangeLog struct {
	ID        string    `json:"id"`
	FlagID    string    `json:"flag_id"`
	Action    string    `json:"action"`
	Before    string    `json:"before"`
	After     string    `json:"after"`
	Operator  string    `json:"operator"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

func (c *ChangeLog) Validate() error {
	c.Action = strings.TrimSpace(c.Action)
	c.FlagID = strings.TrimSpace(c.FlagID)
	if c.FlagID == "" {
		return NewValidationError("flag_id", "所属开关 ID 不能为空")
	}
	if c.Action == "" {
		return NewValidationError("action", "操作类型不能为空")
	}
	validActions := map[string]bool{ChangeLogCreate: true, ChangeLogUpdate: true, ChangeLogToggle: true, ChangeLogArchive: true, ChangeLogDelete: true}
	if !validActions[c.Action] {
		return NewValidationError("action", "操作类型不合法")
	}
	return nil
}

type ChangeLogFilter struct {
	FlagID   string
	Action   string
	Operator string
}

func (cf ChangeLogFilter) Match(c *ChangeLog) bool {
	if cf.FlagID != "" && c.FlagID != cf.FlagID {
		return false
	}
	if cf.Action != "" && c.Action != cf.Action {
		return false
	}
	if cf.Operator != "" && c.Operator != cf.Operator {
		return false
	}
	return true
}
