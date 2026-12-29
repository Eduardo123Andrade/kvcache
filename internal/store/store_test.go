package store

import (
	"testing"
	"time"
)

func TestNewWithClockNilUsesSystemClock(t *testing.T) {
	s := NewWithClock(nil)

	k := "key"
	before := time.Now()

	err := s.Set(k, "value")

	after := time.Now()

	if err != nil {
		t.Fatalf("Set(%q) got %v, want %v", k, err, nil)
	}

	got, ok := s.getEntry(k)

	if !ok {
		t.Fatalf("getEntry(%q) got %t, want %t", k, ok, true)
	}

	if got.savedAt.Before(before) || got.savedAt.After(after) {
		t.Errorf("savedAt: got %v, want between %v and %v", got.savedAt, before, after)
	}
}

func TestNilPointerClock(t *testing.T) {
	t.Run("fake", func(t *testing.T) {
		var fc *FakeClock
		var c Clock = fc
		t.Log(fc == nil, c == nil)

		NewWithClock(fc).Set("a", "1")
	})

	t.Run("real", func(t *testing.T) {
		var rc *realClock
		var c Clock = rc
		t.Log(rc == nil, c == nil)

		NewWithClock(rc).Set("a", "1")
	})
}
