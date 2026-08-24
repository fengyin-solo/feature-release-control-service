package service

import (
	"sort"

	"featureflag/internal/model"
	"featureflag/internal/store"
)

type SnapshotService struct{ registry *store.Registry }

func NewSnapshotService(registry *store.Registry) *SnapshotService {
	return &SnapshotService{registry: registry}
}

func (s *SnapshotService) EnabledKeys() []string {
	snapshot := s.registry.Snapshot()
	keys := make([]string, 0, len(snapshot))
	for key, flag := range snapshot {
		if flag.Enabled {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

func (s *SnapshotService) Replace(flag model.SnapshotFlag) { s.registry.Put(flag) }
