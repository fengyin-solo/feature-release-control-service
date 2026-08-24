package store

import (
	"sync"

	"featureflag/internal/model"
)

type MemoryStore struct {
	mu          sync.RWMutex
	flags       map[string]*model.Flag
	rules       map[string]*model.Rule
	groups      map[string]*model.Group
	changeLogs  map[string]*model.ChangeLog
	evaluations map[string]*model.Evaluation
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		flags:       make(map[string]*model.Flag),
		rules:       make(map[string]*model.Rule),
		groups:      make(map[string]*model.Group),
		changeLogs:  make(map[string]*model.ChangeLog),
		evaluations: make(map[string]*model.Evaluation),
	}
}

var _ Store = (*MemoryStore)(nil)
