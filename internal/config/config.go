package config

import "fmt"

type Config struct {
	RequiredLabels map[string]string
	MaxPageSize    int
}

func Load(labels map[string]string) Config {
	out := Config{RequiredLabels: make(map[string]string, len(labels)), MaxPageSize: 100}
	for key, value := range labels {
		out.RequiredLabels[key] = value
	}
	return out
}

func (c Config) String() string { return fmt.Sprintf("max_page_size=%d", c.MaxPageSize) }
