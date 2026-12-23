package store

import (
	"testing"
	"time"
)

func TestAge(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(s *Store)
		key         string
		advanceTime time.Duration
		wantAge     time.Duration
		wantOK      bool
	}{
		{
			name:        "age return ok false when key not exists",
			setup:       func(s *Store) {},
			key:         "nope",
			advanceTime: 0,
			wantAge:     0,
			wantOK:      false,
		},
		{
			name: "age return duration 0 and ok true when key exists",
			setup: func(s *Store) {
				s.Set("yep", "has-value")
			},
			key:         "yep",
			advanceTime: 0,
			wantAge:     0,
			wantOK:      true,
		},
		{
			name: "age return duration 1 hour and ok true",
			setup: func(s *Store) {
				s.Set("advanced", "1h")
			},
			key:         "advanced",
			advanceTime: time.Hour,
			wantAge:     time.Hour,
			wantOK:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC)
			clock := &FakeClock{now: start}
			s := NewWithClock(clock)

			tt.setup(s)

			clock.Advance(tt.advanceTime)

			d, ok := s.Age(tt.key)

			if ok != tt.wantOK {
				t.Errorf("Age(%q) ok: got %t want %t", tt.key, ok, tt.wantOK)
			}

			if d != tt.wantAge {
				t.Errorf("Age(%q) age: got %v want %v", tt.key, d, tt.wantAge)
			}
		})
	}
}
