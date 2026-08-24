package service

import (
	"featureflag/internal/builder"
	"featureflag/internal/model"
	"featureflag/internal/store"
)

type PlanService struct{ Store *store.PlanStore }

func (s *PlanService) Create(key string, steps []string) error {
	plan, err := builder.Build(key, steps)
	if err != nil {
		return err
	}
	s.Store.Save(plan)
	return nil
}
func (s *PlanService) Get(key string) (model.Plan, bool) { return s.Store.Get(key) }
