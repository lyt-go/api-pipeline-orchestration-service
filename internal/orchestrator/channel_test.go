package orchestrator

import (
	"testing"
	"time"
)

func TestInvalidEndpointClosesCollection(t *testing.T) {
	type outcome struct {
		values []string
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		values, err := CollectEndpoints([]string{"https://a.local", ""})
		done <- outcome{values: values, err: err}
	}()
	returned := false
	valid := false
	select {
	case got := <-done:
		returned = true
		valid = got.err != nil && len(got.values) == 1
	case <-time.After(60 * time.Millisecond):
	}
	if !returned || !valid {
		t.Fatalf("invalid endpoint left the collection waiting instead of returning its partial result and error")
	}
}
