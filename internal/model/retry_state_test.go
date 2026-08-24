package model_test

import (
	"testing"

	"featureflag/internal/model"
	"featureflag/internal/service"
	"featureflag/internal/store"
)

func TestRetryStateMonotonicity(t *testing.T) {
	t.Run("state stays monotonic", func(t *testing.T) {
		states := store.NewStateStore()
		svc := &service.RetryService{Store: states, SideEffects: make(map[string]int)}
		svc.Apply(model.ReleaseState{Key: "search-ranking", Version: 2, Status: "succeeded"})
		svc.Apply(model.ReleaseState{Key: "search-ranking", Version: 1, Status: "succeeded"})
		current := states.Get("search-ranking")
		if current.Version != 2 || current.Status != "succeeded" {
			t.Fatalf("late callback rolled state back to %+v", current)
		}
	})
	t.Run("activation is idempotent", func(t *testing.T) {
		states := store.NewStateStore()
		svc := &service.RetryService{Store: states, SideEffects: make(map[string]int)}
		svc.Apply(model.ReleaseState{Key: "search-ranking", Version: 2, Status: "succeeded"})
		svc.Apply(model.ReleaseState{Key: "search-ranking", Version: 1, Status: "succeeded"})
		total := 0
		for _, count := range svc.SideEffects {
			total += count
		}
		if total != 1 {
			t.Fatalf("late callback repeated external activation %d times", total)
		}
	})
}
