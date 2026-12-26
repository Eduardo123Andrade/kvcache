package store

import (
	"errors"
	"strings"
	"testing"
)

func TestSet(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(s *Store)
		key       string
		value     string
		wantValue string
		wantOK    bool
		wantErr   error
	}{
		{
			name:      "set saves a new key",
			setup:     func(s *Store) {},
			key:       "lang",
			value:     "go",
			wantValue: "go",
			wantOK:    true,
		},
		{
			name: "overwriting a key replaces the value",
			setup: func(s *Store) {
				s.Set("key1", "value1")
			},
			key:       "key1",
			value:     "value2",
			wantValue: "value2",
			wantOK:    true,
		},
		{
			name:      "empty key returns ErrEmptyKey",
			setup:     func(s *Store) {},
			key:       "",
			value:     "value-empty",
			wantValue: "",
			wantOK:    false,
			wantErr:   ErrEmptyKey,
		},
		{
			name:      "key with exactly max length is accepted",
			setup:     func(s *Store) {},
			key:       strings.Repeat("a", MaxKeyLen),
			value:     "exactly-length-key",
			wantValue: "exactly-length-key",
			wantOK:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New()
			tt.setup(s)

			err := s.Set(tt.key, tt.value)

			assertError(t, err, tt.wantErr)
			assertGet(t, s, tt.key, tt.wantValue, tt.wantOK)
		})
	}

	t.Run("key longer than max returns KeyTooLongError", func(t *testing.T) {
		s := New()
		key := strings.Repeat("a", MaxKeyLen+1)

		err := s.Set(key, "value")

		var target *KeyTooLongError

		if !errors.As(err, &target) {
			t.Fatalf("got %v, want *KeyTooLongError", err)
		}

		if target.Len != len(key) {
			t.Errorf("KeyTooLongError.Len: got %d, want %d", target.Len, len(key))
		}

		if target.Max != MaxKeyLen {
			t.Errorf("KeyTooLongError.Max: got %d, want %d", target.Max, MaxKeyLen)
		}

		assertGet(t, s, key, "", false)

	})
}
