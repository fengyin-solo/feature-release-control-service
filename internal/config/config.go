package config

import "fmt"

type Config struct {
	RequiredLabels map[string]string
	MaxPageSize    int
}

func Load(labels map[string]string) Config {
	out := Config{MaxPageSize: 100}
	if len(labels) > 0 {
		out.RequiredLabels = make(map[string]string, len(labels))
	}
	for key, value := range labels {
		out.RequiredLabels[key] = value
	}
	return out
}

func (c Config) String() string { return fmt.Sprintf("max_page_size=%d", c.MaxPageSize) }
