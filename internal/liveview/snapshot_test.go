package liveview

import (
	"reflect"
	"testing"

	"connpool/internal/livepool"
)

func TestCapturedPoolViewDoesNotChangeAfterLaterUpdates(t *testing.T) {
	store := livepool.New()
	store.Set("conn-a", "idle")
	view := Capture(store)
	store.Set("conn-a", "active")
	store.Set("conn-b", "idle")
	if got := view.Counts(); !reflect.DeepEqual(got, map[string]int{"idle": 1}) {
		t.Fatalf("captured pool view changed after later updates: %v", got)
	}
}
