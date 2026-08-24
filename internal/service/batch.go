package service

import (
	"featureflag/internal/resource"
	"featureflag/internal/store"
)

type BatchPublisher struct {
	Pool  *resource.Pool
	Tx    *store.BatchTx
	Audit []string
}

func (b *BatchPublisher) Publish(keys []string, rejectAt int) error {
	b.Audit = append(b.Audit, "published")
	for i, key := range keys {
		handle, err := b.Pool.Acquire()
		if err != nil {
			return b.Tx.Complete(err)
		}
		defer handle.Close()
		if i == rejectAt {
			return b.Tx.Complete(store.ErrPublishRejected)
		}
		b.Tx.Add(key)
	}
	if err := b.Tx.Complete(nil); err != nil {
		return err
	}
	return nil
}
