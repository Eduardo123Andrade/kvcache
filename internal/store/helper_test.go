package store

import (
	"errors"
	"testing"
)

func assertGet(t testing.TB, s *Store, key, wantValue string, wantOK bool) {
	t.Helper()

	got, ok := s.Get(key)

	if ok != wantOK {
		t.Fatalf("Get(%q) ok: got %t want %t", key, ok, wantOK)
	}

	if got != wantValue {
		t.Errorf("Get(%q) value: got %q want %q", key, got, wantValue)
	}
}

func assertError(t testing.TB, got, wantErr error) {
	t.Helper()

	if !errors.Is(got, wantErr) {
		t.Fatalf("error: got %v, want %v", got, wantErr)
	}
}
