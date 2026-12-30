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

// ClockFunc adapts an ordinary function to the Clock interface, in the same way
// that http.HandlerFunc adapts a function to http.Handler.
// ClockFunc(f) is a conversion: it does not call f. The function runs only when
// the Store calls Now.
type ClockFunc func() time.Time

func (c ClockFunc) Now() time.Time {
	return c()
}

func TestFakeClock(t *testing.T) {
	start := time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC)
	clock := &FakeClock{now: start}

	clock.Advance(time.Hour)

	if got := clock.Now().Sub(start); got != time.Hour {
		t.Errorf("after Advance(1h): got %v want %v", got, time.Hour)
	}
}

func TestClockFunc(t *testing.T) {
	start := time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC)
	clock := &FakeClock{now: start}

	s := NewWithClock(ClockFunc(clock.Now))

	k := "key"

	err := s.Set(k, "value")

	if err != nil {
		t.Fatalf("Set(%q) got %v, want %v", k, err, nil)
	}

	got, ok := s.getEntry(k)

	if !ok {
		t.Fatalf("getEntry(%q) got %t, want %t", k, ok, true)
	}

	if !got.savedAt.Equal(start) {
		t.Errorf("savedAt: got %v, want %v", got.savedAt, start)
	}
}
