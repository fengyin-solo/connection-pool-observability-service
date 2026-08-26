package retryworker

import "connpool/internal/retrystate"

// Coordinator 协调一次连接探测（含失败后的重试）。
//
// 语义约定：
//   - 同一次操作只会触发一次外部探测调用：首轮执行外部探测（EffectCalls 自增），
//     即便首轮探测失败并触发了重试，重试复用同一次外部调用，不会再次自增。
//   - 状态通过版本号（Version）单调推进：重试时版本递增。这样第一轮晚到的
//     过期回调（携带旧版本号）在 retrystate.Store.Update 处被版本守护拦截，
//     不会把已成功的状态倒退回 running。
type Coordinator struct {
	Store       *retrystate.Store
	EffectCalls int
}

// Run 模拟“首轮探测 → 失败 → 重试成功 → 首轮晚到的回调到达”的完整过程。
func (c *Coordinator) Run(id string) {
	// 首轮探测：标记 running 并执行外部探测。整个操作只在此处产生一次外部调用。
	c.Store.Update(id, retrystate.State{Version: 1, Status: "running"})
	c.EffectCalls++

	// 首轮探测失败，发起重试：版本递增到 2，状态推进到 succeeded。
	// 已在首轮执行过外部探测，重试不再重复调用，EffectCalls 保持不变。
	c.Store.Update(id, retrystate.State{Version: 2, Status: "succeeded"})

	// 首轮晚到的回调在此到达（携带旧版本号 1）。由于 1 < 当前版本 2，
	// retrystate.Store.Update 的版本守护会将其丢弃，最终状态保持 succeeded。
	c.Store.Update(id, retrystate.State{Version: 1, Status: "running"})
}
