package store

import (
	"featureflag/internal/model"
	"sync"
)

type PlanStore struct {
	mu sync.Mutex
	m  map[string]model.Plan
}

func NewPlanStore() *PlanStore { return &PlanStore{m: make(map[string]model.Plan)} }
func (s *PlanStore) Save(plan *model.Plan) {
	if plan == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	copyPlan := *plan
	copyPlan.Steps = append([]string(nil), plan.Steps...)
	s.m[plan.Key] = copyPlan
}
func (s *PlanStore) Get(key string) (model.Plan, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	plan, ok := s.m[key]
	plan.Steps = append([]string(nil), plan.Steps...)
	return plan, ok
}
