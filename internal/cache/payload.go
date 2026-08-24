package cache

import (
	"featureflag/internal/model"
	"sync"
)

type PayloadCache struct {
	mu sync.RWMutex
	m  map[string]model.Payload
}

func NewPayloadCache() *PayloadCache { return &PayloadCache{m: make(map[string]model.Payload)} }
func (c *PayloadCache) Put(p model.Payload) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[p.FlagKey] = model.ClonePayload(p)
}
func (c *PayloadCache) Get(key string) model.Payload {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return model.ClonePayload(c.m[key])
}
