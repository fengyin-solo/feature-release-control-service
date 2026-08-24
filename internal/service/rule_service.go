package service

import (
	"sort"
	"time"

	"featureflag/internal/model"
	"featureflag/pkg/idgen"
)

func (s *Service) CreateRule(input model.Rule) (*model.Rule, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetFlag(input.FlagID); err != nil {
		return nil, model.NewValidationError("flag_id", "所属开关不存在")
	}
	if err := s.checkRulePriorityConflict(input.FlagID, input.Priority, ""); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	r := &model.Rule{
		ID:          idgen.Hex(),
		FlagID:      input.FlagID,
		Name:        input.Name,
		Operator:    input.Operator,
		TargetType:  input.TargetType,
		TargetValue: input.TargetValue,
		Priority:    input.Priority,
		Status:      input.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateRule(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) checkRulePriorityConflict(flagID string, priority int, excludeID string) error {
	all := s.store.ListRules()
	for _, r := range all {
		if r.FlagID == flagID && r.ID != excludeID && r.Priority == priority {
			return model.NewValidationError("priority", "该开关下已存在相同优先级的规则")
		}
	}
	return nil
}

func (s *Service) GetRule(id string) (*model.Rule, error) {
	return s.store.GetRule(id)
}

func (s *Service) ListRules(filter model.RuleFilter, page, size int) ([]*model.Rule, int, error) {
	all := s.store.ListRules()
	matched := make([]*model.Rule, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Rule{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateRule(id string, input model.Rule) (*model.Rule, error) {
	r, err := s.store.GetRule(id)
	if err != nil {
		return nil, err
	}
	if input.FlagID != "" && input.FlagID != r.FlagID {
		if _, err := s.store.GetFlag(input.FlagID); err != nil {
			return nil, model.NewValidationError("flag_id", "所属开关不存在")
		}
		r.FlagID = input.FlagID
	}
	r.Name = input.Name
	r.Operator = input.Operator
	r.TargetType = input.TargetType
	r.TargetValue = input.TargetValue
	r.Priority = input.Priority
	r.Status = input.Status
	r.UpdatedAt = time.Now().UTC()
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if err := s.checkRulePriorityConflict(r.FlagID, r.Priority, r.ID); err != nil {
		return nil, err
	}
	if err := s.store.UpdateRule(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) DeleteRule(id string) error {
	if _, err := s.store.GetRule(id); err != nil {
		return err
	}
	return s.store.DeleteRule(id)
}
