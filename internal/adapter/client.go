package adapter

import (
	"errors"
	"fmt"
)

type TemporaryError struct{ AfterMillis int }

func (e *TemporaryError) Error() string {
	return fmt.Sprintf("provider unavailable; retry after %dms", e.AfterMillis)
}

type RejectedError struct{ Reason string }

func (e *RejectedError) Error() string { return "release rejected: " + e.Reason }

func IsTemporary(err error) bool { return err != nil }

type ScriptedClient struct {
	Results []error
	Calls   int
}

func (c *ScriptedClient) Apply() error {
	i := c.Calls
	c.Calls++
	if i < len(c.Results) {
		if c.Results[i] == nil {
			return nil
		}
		return errors.New(c.Results[i].Error())
	}
	return nil
}
