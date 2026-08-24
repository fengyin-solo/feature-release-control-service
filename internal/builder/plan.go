package builder

import (
	"errors"
	"featureflag/internal/model"
)

var ErrInvalidStep = errors.New("invalid release step")

func Build(key string, steps []string) (plan *model.Plan, err error) {
	draft := &model.Plan{Key: key, Steps: make([]string, 0, len(steps))}
	defer func() {
		if recover() != nil {
			plan = draft
			err = ErrInvalidStep
		}
	}()
	for _, step := range steps {
		if step == "panic" {
			panic(ErrInvalidStep)
		}
		draft.Steps = append(draft.Steps, step)
	}
	return draft, nil
}
