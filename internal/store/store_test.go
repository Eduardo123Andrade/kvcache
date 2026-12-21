package store

import (
	"testing"
)

func TestStore(t *testing.T) {
	t.Run("get returns the value saved by set", func(t *testing.T) {
		s := New()
		s.Set("lang", "go")

		got, ok := s.Get("lang")

		if !ok {
			t.Fatalf("expected key %q to exist", "lang")
		}
		if got != "go" {
			t.Errorf("got %q want %q", got, "go")
		}
	})

	t.Run("get on missing key returns empty and false", func(t *testing.T) {
		s := New()
		got, ok := s.Get("nope")

		if ok {
			t.Errorf("got %t want %t", ok, false)
		}

		if got != "" {
			t.Errorf("got %q want %q", got, "")
		}
	})

	t.Run("get on key set to empty string returns empty and true", func(t *testing.T) {
		s := New()
		s.Set("empty", "")

		got, ok := s.Get("empty")

		if !ok {
			t.Fatalf("expected key %q to exist", "empty")
		}
		if got != "" {
			t.Errorf("got %q want %q", got, "")
		}
	})
}
