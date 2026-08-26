package leasefile

import "errors"

var ErrExhausted = errors.New("probe handles exhausted")

type Limiter struct {
	tokens chan struct{}
}

type Handle struct {
	limiter  *Limiter
	complete bool
	closed   bool
}

func New(limit int) *Limiter { return &Limiter{tokens: make(chan struct{}, limit)} }

func (l *Limiter) Open() (*Handle, error) {
	select {
	case l.tokens <- struct{}{}:
		return &Handle{limiter: l}, nil
	default:
		return nil, ErrExhausted
	}
}

func (h *Handle) Complete() { h.complete = true }

// Close releases the limiter token back to the pool. It must release the
// token regardless of whether Complete was called: a handle opened against a
// bad address never reaches Complete, but it still consumed a token and must
// give it back so failed probes don't leak handles and exhaust the limiter.
func (h *Handle) Close() {
	if h.closed {
		return
	}
	h.closed = true
	<-h.limiter.tokens
}

func (l *Limiter) Active() int { return len(l.tokens) }
