package service

import (
	"featureflag/internal/config"
	"featureflag/internal/validation"
)

type ConfigurationService struct {
	Config    config.Config
	Validator validation.Validator
}

func NewConfigurationService(labels map[string]string) *ConfigurationService {
	cfg := config.Load(labels)
	return &ConfigurationService{Config: cfg, Validator: validation.NewRequired(cfg.RequiredLabels)}
}
func (s *ConfigurationService) AddRequired(key, value string) {
	if s.Config.RequiredLabels == nil {
		s.Config.RequiredLabels = make(map[string]string)
	}
	s.Config.RequiredLabels[key] = value
	s.Validator = validation.NewRequired(s.Config.RequiredLabels)
}
func (s *ConfigurationService) Check(labels map[string]string) error {
	if s.Validator == nil {
		return nil
	}
	return s.Validator.Validate(labels)
}
