package store

import (
	"sync"

	"featureflag/internal/model"
)

type Registry struct {
	mu    sync.RWMutex
	flags map[string]model.SnapshotFlag
}

func NewRegistry() *Registry { return &Registry{flags: make(map[string]model.SnapshotFlag)} }

func (r *Registry) Put(flag model.SnapshotFlag) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.flags[flag.Key] = model.CloneSnapshotFlag(flag)
}

func (r *Registry) Snapshot() map[string]model.SnapshotFlag {
	return r.flags
}
