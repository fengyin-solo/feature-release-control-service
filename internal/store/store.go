// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"featureflag/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Flag
	CreateFlag(f *model.Flag) error
	GetFlag(id string) (*model.Flag, error)
	GetFlagByKey(key string) (*model.Flag, error)
	ListFlags() []*model.Flag
	UpdateFlag(f *model.Flag) error
	DeleteFlag(id string) error

	// Rule
	CreateRule(r *model.Rule) error
	GetRule(id string) (*model.Rule, error)
	ListRules() []*model.Rule
	UpdateRule(r *model.Rule) error
	DeleteRule(id string) error

	// Group
	CreateGroup(g *model.Group) error
	GetGroup(id string) (*model.Group, error)
	GetGroupByName(name string) (*model.Group, error)
	ListGroups() []*model.Group
	UpdateGroup(g *model.Group) error
	DeleteGroup(id string) error

	// ChangeLog
	CreateChangeLog(c *model.ChangeLog) error
	GetChangeLog(id string) (*model.ChangeLog, error)
	ListChangeLogs() []*model.ChangeLog

	// Evaluation
	CreateEvaluation(e *model.Evaluation) error
	GetEvaluation(id string) (*model.Evaluation, error)
	ListEvaluations() []*model.Evaluation
}
