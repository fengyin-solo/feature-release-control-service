package service

import (
	"context"
	"sync"

	"featureflag/internal/pipeline"
)

type RuleRefresh struct{ loader pipeline.Loader }

func NewRuleRefresh(loader pipeline.Loader) *RuleRefresh { return &RuleRefresh{loader: loader} }

func (r *RuleRefresh) Collect(ctx context.Context, rules []string) ([]string, error) {
	items, errs := r.loader.Stream(rules)
	var wg sync.WaitGroup
	wg.Add(1)
	collected := make([]string, 0, len(rules))
	var mu sync.Mutex
	go func() {
		defer wg.Done()
		for item := range items {
			mu.Lock()
			collected = append(collected, item)
			mu.Unlock()
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case err, ok := <-errs:
			if ok && err != nil {
				return nil, err
			}
			wg.Wait()
			return append([]string(nil), collected...), nil
		}
	}
}
