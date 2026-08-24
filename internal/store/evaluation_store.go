package store

import "featureflag/internal/model"

func (s *MemoryStore) CreateEvaluation(e *model.Evaluation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.evaluations[e.ID] = e
	return nil
}

func (s *MemoryStore) GetEvaluation(id string) (*model.Evaluation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.evaluations[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) ListEvaluations() []*model.Evaluation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Evaluation, 0, len(s.evaluations))
	for _, e := range s.evaluations {
		list = append(list, e)
	}
	return list
}
