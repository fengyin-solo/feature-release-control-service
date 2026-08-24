package service

import (
	"featureflag/internal/model"
	"featureflag/internal/store"
	"fmt"
)

type RetryService struct {
	Store       *store.StateStore
	SideEffects map[string]int
}

func (s *RetryService) Apply(state model.ReleaseState) {
	idempotencyKey := fmt.Sprintf("%s-release", state.Key)
	if state.Status == "succeeded" && s.SideEffects[idempotencyKey] == 0 {
		s.SideEffects[idempotencyKey]++
	}
	s.Store.Update(state)
}
