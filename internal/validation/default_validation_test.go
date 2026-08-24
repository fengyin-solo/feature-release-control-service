package validation_test

import (
	"testing"

	"featureflag/internal/service"
)

func TestDefaultValidationLifecycle(t *testing.T) {
	t.Run("empty defaults", func(t *testing.T) {
		svc := service.NewConfigurationService(nil)
		panicked := false
		func() { defer func() { panicked = recover() != nil }(); _ = svc.Check(map[string]string{}) }()
		if panicked {
			t.Fatal("empty default configuration panicked during validation")
		}
	})
	t.Run("add required label", func(t *testing.T) {
		svc := service.NewConfigurationService(nil)
		panicked := false
		func() { defer func() { panicked = recover() != nil }(); svc.AddRequired("region", "east") }()
		if panicked {
			t.Fatal("adding the first required label panicked")
		}
		if err := svc.Check(map[string]string{}); err == nil {
			t.Fatal("new required label was silently bypassed")
		}
		if err := svc.Check(map[string]string{"region": "east"}); err != nil {
			t.Fatalf("matching label failed validation: %v", err)
		}
	})
}
