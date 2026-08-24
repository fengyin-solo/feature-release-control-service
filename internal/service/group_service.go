package service

import (
	"sort"
	"time"

	"featureflag/internal/model"
	"featureflag/pkg/idgen"
)

func (s *Service) CreateGroup(input model.Group) (*model.Group, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	g := &model.Group{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Description: input.Description,
		Members:     input.Members,
		Status:      input.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateGroup(g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) GetGroup(id string) (*model.Group, error) {
	return s.store.GetGroup(id)
}

func (s *Service) ListGroups(filter model.GroupFilter, page, size int) ([]*model.Group, int, error) {
	all := s.store.ListGroups()
	matched := make([]*model.Group, 0, len(all))
	for _, g := range all {
		if filter.Match(g) {
			matched = append(matched, g)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Group{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateGroup(id string, input model.Group) (*model.Group, error) {
	g, err := s.store.GetGroup(id)
	if err != nil {
		return nil, err
	}
	g.Name = input.Name
	g.Description = input.Description
	g.Status = input.Status
	g.UpdatedAt = time.Now().UTC()
	if err := g.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateGroup(g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) DeleteGroup(id string) error {
	if _, err := s.store.GetGroup(id); err != nil {
		return err
	}
	return s.store.DeleteGroup(id)
}

func (s *Service) AddGroupMember(id string, member string) (*model.Group, error) {
	g, err := s.store.GetGroup(id)
	if err != nil {
		return nil, err
	}
	g.AddMember(member)
	g.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateGroup(g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) RemoveGroupMember(id string, member string) (*model.Group, error) {
	g, err := s.store.GetGroup(id)
	if err != nil {
		return nil, err
	}
	g.RemoveMember(member)
	g.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateGroup(g); err != nil {
		return nil, err
	}
	return g, nil
}
