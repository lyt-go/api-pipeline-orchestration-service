package orchestrator

import (
	"strings"
	"testing"

	"apiorchestration/internal/runtimekit"
)

func TestQueuedBatchKeepsSubmissionSnapshot(t *testing.T) {
	gate := make(chan struct{})
	cache := runtimekit.NewSnapshotCache()
	collector := NewBatchCollector(cache, gate)
	payload := []byte("alpha")
	result := collector.Submit("batch-1", payload)
	copy(payload, []byte("omega"))
	close(gate)
	exported := <-result
	cached := cache.Get("batch-1")
	if string(exported) != "alpha" || string(cached) != "alpha" || !strings.EqualFold(string(exported), string(cached)) {
		t.Fatalf("queued batch changed after the caller reused its request buffer")
	}
}
