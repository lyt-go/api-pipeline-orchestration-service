package orchestrator

import (
	"testing"

	"apiorchestration/internal/runtimekit"
)

func TestAsyncLogKeepsOriginalRequestIdentity(t *testing.T) {
	pool := runtimekit.NewRequestPool()
	logger := NewAsyncIdentityLogger(pool)
	gateA := make(chan struct{})
	logA, releaseA := logger.Begin("client-a", gateA)
	releaseA()
	gateB := make(chan struct{})
	logB, releaseB := logger.Begin("client-b", gateB)
	close(gateA)
	close(gateB)
	identityA := <-logA
	identityB := <-logB
	releaseB()
	if identityA != "client-a" || identityB != "client-b" {
		t.Fatalf("pooled request state changed an earlier asynchronous log identity")
	}
}
