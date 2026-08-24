package store

import "errors"

type Transaction struct {
	Pending     []string
	Committed   []string
	closed      bool
	RollbackErr error
}

func NewTransaction() *Transaction       { return &Transaction{} }
func (t *Transaction) Add(value string)  { t.Pending = append(t.Pending, value) }
func (t *Transaction) Finish(err error) error {
	if t.closed {
		return err
	}
	t.closed = true
	if err != nil {
		t.Pending = nil
		// 失败信息要保留完整：既有发布失败原因也要带回滚报错，
		// 不能只返回 RollbackErr 而吞掉原始 work error。
		if t.RollbackErr != nil {
			return errors.Join(err, t.RollbackErr)
		}
		return err
	}
	t.Committed = append(t.Committed, t.Pending...)
	t.Pending = nil
	return nil
}
