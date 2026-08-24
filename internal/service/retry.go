package service

import (
	"featureflag/internal/model"
	"featureflag/internal/store"
)

type RetryService struct {
	Store       *store.StateStore
	SideEffects map[string]int
}

func (s *RetryService) Apply(state model.ReleaseState) {
	// Commit the state first. A stale callback from an earlier attempt is
	// rejected by the store (older version), so the side effect below never
	// runs for superseded attempts.
	if !s.Store.Update(state) {
		return
	}
	// The idempotency key is scoped to the release key only, not the
	// per-attempt version, so a later attempt and a delayed earlier callback
	// share the same key and the external activation happens at most once.
	idempotencyKey := state.Key + "-release"
	if state.Status == "succeeded" && s.SideEffects[idempotencyKey] == 0 {
		s.SideEffects[idempotencyKey]++
	}
}
