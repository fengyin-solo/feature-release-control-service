package service_test

import (
	"errors"
	"testing"

	"featureflag/internal/adapter"
	"featureflag/internal/service"
	"featureflag/internal/store"
)

func TestApplyErrorClassification(t *testing.T) {
	t.Run("temporary error retries", func(t *testing.T) {
		temporary := &adapter.TemporaryError{AfterMillis: 5}
		client := &adapter.ScriptedClient{Results: []error{temporary, nil}}
		tx := store.NewTransaction()
		if err := (&service.ApplyService{Client: client, Tx: tx}).Apply("nav-refresh"); err != nil {
			t.Fatalf("temporary apply did not recover: %v", err)
		}
		if client.Calls != 2 || len(tx.Committed) != 1 || tx.Committed[0] != "nav-refresh" {
			t.Fatalf("temporary retry produced calls=%d committed=%v", client.Calls, tx.Committed)
		}
	})
	t.Run("business rejection stops", func(t *testing.T) {
		rejected := &adapter.RejectedError{Reason: "segment denied"}
		rejectedClient := &adapter.ScriptedClient{Results: []error{rejected}}
		rejectedTx := store.NewTransaction()
		err := (&service.ApplyService{Client: rejectedClient, Tx: rejectedTx}).Apply("promo-copy")
		if !errors.Is(err, rejected) {
			t.Fatalf("business rejection type was lost: %v", err)
		}
		if rejectedClient.Calls != 1 || len(rejectedTx.Committed) != 0 {
			t.Fatalf("business rejection was retried or committed: calls=%d committed=%v", rejectedClient.Calls, rejectedTx.Committed)
		}
	})
}
