package retryworker

import "connpool/internal/retrystate"

type Coordinator struct {
	Store       *retrystate.Store
	EffectCalls int
}

func (c *Coordinator) Run(id string) {
	c.Store.Update(id, retrystate.State{Version: 1, Status: "running"})
	c.EffectCalls++
	c.Store.Update(id, retrystate.State{Version: 2, Status: "succeeded"})
	c.EffectCalls++
	c.Store.Update(id, retrystate.State{Version: 1, Status: "running"})
}
