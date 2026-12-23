package store

import (
	"testing"
	"time"
)

type FakeClock struct {
	now time.Time
}

func (fc *FakeClock) Now() time.Time {
	return fc.now
}

func (fc *FakeClock) Advance(d time.Duration) {
	fc.now = fc.now.Add(d)
}

func TestFakeClock(t *testing.T) {
	start := time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC)
	clock := &FakeClock{now: start}

	clock.Advance(time.Hour)

	if got := clock.Now().Sub(start); got != time.Hour {
		t.Errorf("after Advance(1h): got %v want %v", got, time.Hour)
	}
}
