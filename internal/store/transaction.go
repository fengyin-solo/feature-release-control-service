package store

type Transaction struct {
	Pending   []string
	Committed []string
	closed    bool
}

func NewTransaction() *Transaction      { return &Transaction{} }
func (t *Transaction) Add(value string) { t.Pending = append(t.Pending, value) }
func (t *Transaction) Finish(err error) error {
	if t.closed {
		return err
	}
	t.closed = true
	if err != nil {
		t.Pending = nil
		return err
	}
	t.Committed = append(t.Committed, t.Pending...)
	t.Pending = nil
	return nil
}
