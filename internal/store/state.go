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
	current := s.m[next.Key]
	if next.Version < current.Version {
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
