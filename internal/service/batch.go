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
	for i, key := range keys {
		handle, err := b.Pool.Acquire()
		if err != nil {
			return b.Tx.Complete(err)
		}
		if i == rejectAt {
			handle.Close()
			return b.Tx.Complete(store.ErrPublishRejected)
		}
		b.Tx.Add(key)
		handle.Close()
	}
	if err := b.Tx.Complete(nil); err != nil {
		return err
	}
	b.Audit = append(b.Audit, "published")
	return nil
}
