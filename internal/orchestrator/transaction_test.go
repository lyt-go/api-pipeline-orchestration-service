package orchestrator

import (
	"testing"

	"apiorchestration/internal/runtimekit"
)

func TestPublishRetryDoesNotRepeatCommittedWrite(t *testing.T) {
	store := &runtimekit.TxStore{}
	publisher := &runtimekit.Publisher{}
	result := CommitAndPublish(store, publisher)
	attempts, events := publisher.Counts()
	if result.Status != "success" || result.Error != nil || store.Writes() != 1 || attempts != 2 || events != 1 {
		t.Fatalf("temporary publish failure repeated the committed write or reported the wrong final state")
	}
}
