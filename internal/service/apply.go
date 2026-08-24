package service

import (
	"featureflag/internal/adapter"
	"featureflag/internal/store"
)

type ApplyService struct {
	Client *adapter.ScriptedClient
	Tx     *store.Transaction
}

func (s *ApplyService) Apply(key string) error {
	for attempt := 0; attempt < 2; attempt++ {
		err := s.Client.Apply()
		if err == nil {
			s.Tx.Add(key)
			return s.Tx.Finish(nil)
		}
		if !adapter.IsTemporary(err) {
			return s.Tx.Finish(err)
		}
		if attempt == 1 {
			return s.Tx.Finish(err)
		}
	}
	return nil
}
