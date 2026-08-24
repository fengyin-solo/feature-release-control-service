package validation

import "fmt"

type Validator interface{ Validate(map[string]string) error }
type Required struct{ labels map[string]string }

func NewRequired(labels map[string]string) Validator {
	if len(labels) == 0 {
		var required *Required
		return required
	}
	copyLabels := make(map[string]string, len(labels))
	for key, value := range labels {
		copyLabels[key] = value
	}
	return &Required{labels: copyLabels}
}
func (r *Required) Validate(got map[string]string) error {
	for key, value := range r.labels {
		if got[key] != value {
			return fmt.Errorf("required label %s=%s is missing", key, value)
		}
	}
	return nil
}
