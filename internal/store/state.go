package store

import (
	"featureflag/internal/model"
	"sync"
)

type StateStore struct {
	mu sync.Mutex
	m  map[string]model.ReleaseState
}

func NewStateStore() *StateStore { return &StateStore{m: make(map[string]model.ReleaseState)} }
func (s *StateStore) Update(next model.ReleaseState) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Reject a stale callback from an earlier attempt so it cannot roll the
	// state back to an older version.
	if cur, ok := s.m[next.Key]; ok && next.Version < cur.Version {
		return false
	}
	s.m[next.Key] = next
	return true
}
func (s *StateStore) Get(key string) model.ReleaseState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.m[key]
}
