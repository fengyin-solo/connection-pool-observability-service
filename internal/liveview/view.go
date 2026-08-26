package liveview

import "connpool/internal/livepool"

type View struct{ states map[string]string }

func Capture(store *livepool.Store) *View { return &View{states: store.Snapshot()} }

func (v *View) Counts() map[string]int {
	counts := make(map[string]int)
	for _, state := range v.states {
		counts[state]++
	}
	return counts
}
