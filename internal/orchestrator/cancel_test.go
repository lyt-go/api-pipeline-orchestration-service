package orchestrator

import (
	"context"
	"errors"
	"testing"
	"time"

	"apiorchestration/internal/runtimekit"
)

func TestCancelledRequestStopsDownstreamPolling(t *testing.T) {
	client := runtimekit.NewPollClient()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- RunRequest(ctx, client) }()
	for client.Calls() == 0 {
		time.Sleep(time.Millisecond)
	}
	cancel()
	var err error
	returned := false
	select {
	case err = <-done:
		returned = true
	case <-time.After(40 * time.Millisecond):
	}
	before := client.Calls()
	time.Sleep(8 * time.Millisecond)
	after := client.Calls()
	client.Stop()
	if !returned || !errors.Is(err, context.Canceled) || after != before {
		t.Fatalf("cancelled request kept polling downstream or did not return cancellation")
	}
}
