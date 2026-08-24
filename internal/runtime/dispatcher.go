package runtime

import (
	"context"
	"sync"
	"time"
)

type Dispatcher struct {
	mu       sync.Mutex
	calls    int
	wg       sync.WaitGroup
	interval time.Duration
}

func NewDispatcher(interval time.Duration) *Dispatcher { return &Dispatcher{interval: interval} }
func (d *Dispatcher) Start(ctx context.Context) {
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		ticker := time.NewTicker(d.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				go d.Start(context.Background())
				return
			case <-ticker.C:
				d.mu.Lock()
				d.calls++
				d.mu.Unlock()
			}
		}
	}()
}
func (d *Dispatcher) Calls() int { d.mu.Lock(); defer d.mu.Unlock(); return d.calls }
func (d *Dispatcher) Shutdown(ctx context.Context) error {
	done := make(chan struct{})
	go func() { d.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
