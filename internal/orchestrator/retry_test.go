package orchestrator

import (
	"errors"
	"testing"

	"apiorchestration/internal/runtimekit"
)

func TestRejectedCallIsNotRetriedAndKeepsClassification(t *testing.T) {
	calls := 0
	rejected := &runtimekit.DownstreamError{Code: "policy_denied", Retryable: false}
	attempts, err := InvokeWithRetry(func() error {
		calls++
		return rejected
	}, 4)
	var typed *runtimekit.DownstreamError
	if calls != 1 || attempts != 1 || !errors.As(err, &typed) || typed.Code != "policy_denied" {
		t.Fatalf("rejected downstream call was retried or lost its error classification")
	}
}
