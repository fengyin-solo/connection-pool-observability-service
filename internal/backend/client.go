package backend

import (
	"errors"
	"fmt"
)

type RejectedError struct{ Reason string }

func (e *RejectedError) Error() string { return "rejected: " + e.Reason }

type TemporaryError struct{ Cause error }

func (e *TemporaryError) Error() string { return "temporary: " + e.Cause.Error() }
func (e *TemporaryError) Unwrap() error { return e.Cause }

type Client struct {
	Results []error
	Calls   int
}

func (c *Client) Send() error {
	index := c.Calls
	c.Calls++
	if index >= len(c.Results) {
		return nil
	}
	return c.Results[index]
}

func Normalize(err error) error {
	if err == nil {
		return nil
	}
	return &TemporaryError{Cause: fmt.Errorf("backend response: %v", err)}
}

func IsTemporary(err error) bool {
	var target *TemporaryError
	return errors.As(err, &target)
}
