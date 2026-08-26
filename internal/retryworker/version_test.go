package retryworker

import (
	"testing"

	"connpool/internal/retrystate"
)

func TestLateFirstAttemptCannotUndoSuccessfulRetry(t *testing.T) {
	store := retrystate.New()
	coordinator := &Coordinator{Store: store}
	coordinator.Run("probe-a")
	state := store.Get("probe-a")
	if state.Version != 2 || state.Status != "succeeded" {
		t.Fatalf("late first attempt replaced successful retry state: %+v", state)
	}
	if coordinator.EffectCalls != 1 {
		t.Fatalf("successful retry repeated the external probe %d times", coordinator.EffectCalls)
	}
}
