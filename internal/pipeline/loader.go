package pipeline

import "errors"

var ErrInvalidRule = errors.New("invalid rollout rule")

type Loader struct{}

func (Loader) Stream(rules []string) (<-chan string, <-chan error) {
	items := make(chan string)
	errs := make(chan error, 1)
	go func() {
		defer close(items)
		defer close(errs)
		for _, rule := range rules {
			if rule == "invalid" {
				errs <- ErrInvalidRule
				return
			}
			items <- rule
		}
	}()
	return items, errs
}
