package model

import (
	"strings"
	"time"
)

const (
	FlagActive   = "active"
	FlagInactive = "inactive"
	FlagArchived = "archived"
)

const (
	FlagValueTypeBool   = "bool"
	FlagValueTypeString = "string"
	FlagValueTypeInt    = "int"
)

var flagTransitions = map[string]map[string]bool{
	FlagActive:   {FlagInactive: true, FlagArchived: true},
	FlagInactive: {FlagActive: true, FlagArchived: true},
}

func CanTransitionFlag(from, to string) bool {
	if m, ok := flagTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Flag struct {
	ID           string    `json:"id"`
	Key          string    `json:"key"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	ValueType    string    `json:"value_type"`
	DefaultValue string    `json:"default_value"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (f *Flag) Validate() error {
	f.Key = strings.TrimSpace(f.Key)
	f.Name = strings.TrimSpace(f.Name)
	f.ValueType = strings.TrimSpace(f.ValueType)
	f.Status = strings.TrimSpace(f.Status)
	if f.Key == "" {
		return NewValidationError("key", "开关 Key 不能为空")
	}
	if f.Name == "" {
		return NewValidationError("name", "开关名称不能为空")
	}
	if f.ValueType == "" {
		f.ValueType = FlagValueTypeBool
	}
	if f.ValueType != FlagValueTypeBool && f.ValueType != FlagValueTypeString && f.ValueType != FlagValueTypeInt {
		return NewValidationError("value_type", "值类型必须是 bool/string/int")
	}
	if f.Status == "" {
		f.Status = FlagActive
	}
	if f.Status != FlagActive && f.Status != FlagInactive && f.Status != FlagArchived {
		return NewValidationError("status", "开关状态不合法")
	}
	return nil
}

type FlagFilter struct {
	ValueType string
	Status    string
	Keyword   string
}

func (ff FlagFilter) Match(f *Flag) bool {
	if ff.ValueType != "" && f.ValueType != ff.ValueType {
		return false
	}
	if ff.Status != "" && f.Status != ff.Status {
		return false
	}
	if ff.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(ff.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(f.Key), k) &&
			!strings.Contains(strings.ToLower(f.Name), k) {
			return false
		}
	}
	return true
}
