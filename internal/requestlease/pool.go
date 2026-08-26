package requestlease

import "sync"

type Lease struct {
	ClientID string
	Trace    []string
}

type Pool struct{ values sync.Pool }

func New() *Pool {
	p := &Pool{}
	p.values.New = func() any { return &Lease{} }
	return p
}

func (p *Pool) Acquire(clientID string) *Lease {
	lease := p.values.Get().(*Lease)
	lease.ClientID = clientID
	lease.Trace = append(lease.Trace, "acquire:"+clientID)
	return lease
}

func (p *Pool) Release(lease *Lease) { p.values.Put(lease) }
