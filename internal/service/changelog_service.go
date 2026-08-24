package service

import (
	"sort"
	"time"

	"featureflag/internal/model"
	"featureflag/pkg/idgen"
)

func (s *Service) logChange(flagID, action, before, after, operator string) error {
	c := &model.ChangeLog{
		ID:        idgen.Hex(),
		FlagID:    flagID,
		Action:    action,
		Before:    before,
		After:     after,
		Operator:  operator,
		CreatedAt: time.Now().UTC(),
	}
	return s.store.CreateChangeLog(c)
}

func (s *Service) CreateChangeLog(input model.ChangeLog) (*model.ChangeLog, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	c := &model.ChangeLog{
		ID:        idgen.Hex(),
		FlagID:    input.FlagID,
		Action:    input.Action,
		Before:    input.Before,
		After:     input.After,
		Operator:  input.Operator,
		Reason:    input.Reason,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.store.CreateChangeLog(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetChangeLog(id string) (*model.ChangeLog, error) {
	return s.store.GetChangeLog(id)
}

func (s *Service) ListChangeLogs(filter model.ChangeLogFilter, page, size int) ([]*model.ChangeLog, int, error) {
	all := s.store.ListChangeLogs()
	matched := make([]*model.ChangeLog, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ChangeLog{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}
