package orchestrator

import (
	"testing"

	"apiorchestration/internal/runtimekit"
)

func TestSequentialBatchReleasesPermitPerEndpoint(t *testing.T) {
	pool := runtimekit.NewPermitPool(1)
	err := ProcessBatch(pool, []string{"https://one.local", "https://two.local"})
	permit, nextErr := pool.Acquire()
	if permit != nil {
		permit.Close()
	}
	if err != nil || nextErr != nil || pool.InUse() != 0 {
		t.Fatalf("sequential batch held permits until the whole batch ended and blocked the next request")
	}
}
