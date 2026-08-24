package service

import (
	"sort"
	"time"

	"featureflag/internal/model"
	"featureflag/pkg/idgen"
)

func (s *Service) CreateFlag(input model.Flag) (*model.Flag, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	f := &model.Flag{
		ID:           idgen.Hex(),
		Key:          input.Key,
		Name:         input.Name,
		Description:  input.Description,
		ValueType:    input.ValueType,
		DefaultValue: input.DefaultValue,
		Status:       input.Status,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.store.CreateFlag(f); err != nil {
		return nil, err
	}
	_ = s.logChange(f.ID, model.ChangeLogCreate, "", "", "")
	return f, nil
}

func (s *Service) GetFlag(id string) (*model.Flag, error) {
	return s.store.GetFlag(id)
}

func (s *Service) ListFlags(filter model.FlagFilter, page, size int) ([]*model.Flag, int, error) {
	all := s.store.ListFlags()
	matched := make([]*model.Flag, 0, len(all))
	for _, f := range all {
		if filter.Match(f) {
			matched = append(matched, f)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Flag{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateFlag(id string, input model.Flag) (*model.Flag, error) {
	f, err := s.store.GetFlag(id)
	if err != nil {
		return nil, err
	}
	f.Name = input.Name
	f.Description = input.Description
	f.ValueType = input.ValueType
	f.DefaultValue = input.DefaultValue
	f.UpdatedAt = time.Now().UTC()
	if err := f.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateFlag(f); err != nil {
		return nil, err
	}
	_ = s.logChange(f.ID, model.ChangeLogUpdate, "", "", "")
	return f, nil
}

func (s *Service) DeleteFlag(id string) error {
	if _, err := s.store.GetFlag(id); err != nil {
		return err
	}
	if err := s.store.DeleteFlag(id); err != nil {
		return err
	}
	_ = s.logChange(id, model.ChangeLogDelete, "", "", "")
	return nil
}

func (s *Service) ToggleFlagStatus(id string) (*model.Flag, error) {
	f, err := s.store.GetFlag(id)
	if err != nil {
		return nil, err
	}
	target := model.FlagInactive
	if f.Status == model.FlagInactive {
		target = model.FlagActive
	}
	if !model.CanTransitionFlag(f.Status, target) {
		return nil, model.NewValidationError("status", "当前状态不允许切换")
	}
	f.Status = target
	f.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateFlag(f); err != nil {
		return nil, err
	}
	_ = s.logChange(f.ID, model.ChangeLogToggle, "", "", "")
	return f, nil
}

func (s *Service) ArchiveFlag(id string) (*model.Flag, error) {
	f, err := s.store.GetFlag(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionFlag(f.Status, model.FlagArchived) {
		return nil, model.NewValidationError("status", "当前状态不允许归档")
	}
	f.Status = model.FlagArchived
	f.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateFlag(f); err != nil {
		return nil, err
	}
	_ = s.logChange(f.ID, model.ChangeLogArchive, "", "", "")
	return f, nil
}
