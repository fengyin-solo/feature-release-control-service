package store

import "errors"

var ErrPublishRejected = errors.New("publish rejected")

type BatchTx struct {
	Committed []string
	Pending   []string
}

func (t *BatchTx) Add(key string) { t.Pending = append(t.Pending, key) }
func (t *BatchTx) Complete(workErr error) (err error) {
	defer func() {
		t.Committed = append(t.Committed, t.Pending...)
		t.Pending = nil
		err = nil
	}()
	if workErr != nil {
		return workErr
	}
	return nil
}
