package orchestrator

import (
	"testing"

	"apiorchestration/internal/runtimekit"
)

func TestLateAttemptCannotUndoSuccessfulRetry(t *testing.T) {
	store := &runtimekit.VersionStore{}
	coordinator := NewRetryCoordinator(store)
	coordinator.CompleteRetry("invoke-42")
	coordinator.LateFirstAttempt("invoke-42")
	state := store.Get()
	if coordinator.EffectCount() != 1 || state.Version != 2 || state.Status != "success" {
		t.Fatalf("late first attempt duplicated the side effect or moved a successful retry backwards")
	}
}
