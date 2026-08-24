package adapter_test

import (
	"errors"
	"testing"

	"featureflag/internal/adapter"
	"featureflag/internal/service"
	"featureflag/internal/store"
)

func TestCommitPublicationBoundary(t *testing.T) {
	t.Run("temporary retry publishes once", func(t *testing.T) {
		temporary := &adapter.TemporaryError{AfterMillis: 5}
		tx := store.NewTransaction()
		svc := &service.ApplyService{Client: &adapter.ScriptedClient{Results: []error{temporary, nil}}, Tx: tx}
		if err := svc.Apply("search-layout"); err != nil {
			t.Fatalf("temporary failure did not recover: %v", err)
		}
		if len(svc.Events) != 1 || len(svc.Audit) != 1 || len(tx.Committed) != 1 {
			t.Fatalf("successful retry published duplicate state: events=%v audit=%v committed=%v", svc.Events, svc.Audit, tx.Committed)
		}
	})
	t.Run("rejection never publishes", func(t *testing.T) {
		rejected := &adapter.RejectedError{Reason: "rule conflict"}
		rollback := errors.New("rollback transport error")
		rejectedTx := store.NewTransaction()
		rejectedTx.RollbackErr = rollback
		rejectedSvc := &service.ApplyService{Client: &adapter.ScriptedClient{Results: []error{rejected}}, Tx: rejectedTx}
		err := rejectedSvc.Apply("pricing-banner")
		if !errors.Is(err, rejected) || !errors.Is(err, rollback) {
			t.Fatalf("rejected apply lost error chain: %v", err)
		}
		if len(rejectedSvc.Events) != 0 || len(rejectedSvc.Audit) != 0 || len(rejectedTx.Committed) != 0 {
			t.Fatalf("rejected apply published success: events=%v audit=%v committed=%v", rejectedSvc.Events, rejectedSvc.Audit, rejectedTx.Committed)
		}
	})
}
