package probe

import (
	"context"
	"time"
)

type Client struct {
	Delay time.Duration
	bound context.Context
}

func (c *Client) Bind(ctx context.Context) {
	if c.bound == nil {
		c.bound = ctx
	}
}

func (c *Client) Check(ctx context.Context) error {
	c.Bind(ctx)
	timer := time.NewTimer(c.Delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-c.bound.Done():
		return c.bound.Err()
	}
}
