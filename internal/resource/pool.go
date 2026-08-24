package resource

import "errors"

var ErrLimit = errors.New("resource limit reached")

type Pool struct {
	Limit int
	Open  int
}
type Handle struct {
	pool   *Pool
	closed bool
}

func (p *Pool) Acquire() (*Handle, error) {
	if p.Open >= p.Limit {
		return nil, ErrLimit
	}
	p.Open++
	return &Handle{pool: p}, nil
}
func (h *Handle) Close() error {
	if !h.closed {
		h.closed = true
		h.pool.Open--
	}
	return nil
}
