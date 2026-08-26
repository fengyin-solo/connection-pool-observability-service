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

func (h *Handle) Close() {
	if h.closed || !h.complete {
		return
	}
	h.closed = true
	<-h.limiter.tokens
}

func (l *Limiter) Active() int { return len(l.tokens) }
