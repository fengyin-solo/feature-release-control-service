package service

import (
	"featureflag/internal/adapter"
	"featureflag/internal/store"
)

type ApplyService struct {
	Client *adapter.ScriptedClient
	Tx     *store.Transaction
	Events []string
	Audit  []string
}

func (s *ApplyService) Apply(key string) error {
	for attempt := 0; attempt < 2; attempt++ {
		err := s.Client.Apply()
		if err == nil {
			s.Tx.Add(key)
			// 成功事件与审计只能在事务提交完成后再记录，
			// 否则重试或规则拒绝时会提前留下成功痕迹。
			if finishErr := s.Tx.Finish(nil); finishErr != nil {
				return finishErr
			}
			s.Events = append(s.Events, "applied:"+key)
			s.Audit = append(s.Audit, "succeeded:"+key)
			return nil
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
