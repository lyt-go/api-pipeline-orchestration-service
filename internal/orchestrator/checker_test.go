package orchestrator

import (
	"testing"

	"apiorchestration/internal/runtimekit"
)

func TestDisabledEndpointCheckerIsSafelySkipped(t *testing.T) {
	checker := runtimekit.BuildChecker(false, "https://")
	var recovered any
	var err error
	func() {
		defer func() { recovered = recover() }()
		err = ValidateEndpoint(checker, "http://internal")
	}()
	if recovered != nil || err != nil {
		t.Fatalf("disabled endpoint checker caused a panic or rejected the endpoint")
	}
}
