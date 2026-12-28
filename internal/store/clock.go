package store

import "time"

// A Clock provides the current time to a Store.
type Clock interface {
	// Now returns the current time.
	Now() time.Time
}

type realClock struct{}

func (c *realClock) Now() time.Time {
	return time.Now()
}
