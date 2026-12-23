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
			s, clock := createStoreAndClock()

			tt.setup(s)

			clock.Advance(tt.advanceTime)

			assertAge(t, s, tt.key, tt.wantAge, tt.wantOK)
		})
	}

	t.Run("overwriting a key resets its age", func(t *testing.T) {
		s, clock := createStoreAndClock()

		key := "first-key"

		s.Set(key, "first-value")
		clock.Advance(30 * time.Minute)
		s.Set(key, "second-value")

		assertAge(t, s, key, 0, true)

	})
	t.Run("get does not reset the age", func(t *testing.T) {
		s, clock := createStoreAndClock()
		key := "my-key"

		s.Set(key, "some value")

		advancedTime := 1 * time.Minute

		clock.Advance(advancedTime)

		s.Get(key)

		assertAge(t, s, key, advancedTime, true)
	})

	t.Run("deleted key returns 0 and false", func(t *testing.T) {
		s, _ := createStoreAndClock()
		key := "delete-key"

		s.Set(key, "some value")

		s.Delete(key)

		assertAge(t, s, key, 0, false)

	})
	t.Run("keys saved at different times have different ages", func(t *testing.T) {
		s, clock := createStoreAndClock()

		firstKey := "first-key"

		s.Set(firstKey, "first-value")

		advancedTime := 1 * time.Hour

		clock.Advance(advancedTime)

		secondKey := "second-key"

		s.Set(secondKey, "second-value")

		assertAge(t, s, firstKey, advancedTime, true)
		assertAge(t, s, secondKey, 0, true)
	})
}

func assertAge(t testing.TB, s *Store, key string, wantValue time.Duration, wantOK bool) {
	t.Helper()

	d, got := s.Age(key)

	if got != wantOK {
		t.Fatalf("Age(%q) ok: got %t want %t", key, got, wantOK)
	}

	if d != wantValue {
		t.Errorf("Age(%q) duration: got %v want %v", key, d, wantValue)
	}
}

func createStoreAndClock() (*Store, *FakeClock) {
	start := time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC)
	clock := &FakeClock{now: start}
	return NewWithClock(clock), clock
}
