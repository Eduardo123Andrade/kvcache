package store

import (
	"errors"
	"strings"
	"testing"
)

func TestSetIfAbsent(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(s *Store)
		key        string
		value      string
		wantStored bool
		wantValue  string
		wantOK     bool
		wantErr    error
	}{
		{
			name:       "new key is stored",
			setup:      func(s *Store) {},
			key:        "lang",
			value:      "go",
			wantStored: true,
			wantValue:  "go",
			wantOK:     true,
		},
		{
			name: "existing key keeps the old value",
			setup: func(s *Store) {
				s.Set("lang", "go")
			},
			key:        "lang",
			value:      "rust",
			wantStored: false,
			wantValue:  "go",
			wantOK:     true,
		},
		{
			name:       "empty key returns ErrEmptyKey",
			setup:      func(s *Store) {},
			key:        "",
			value:      "value-empty",
			wantStored: false,
			wantValue:  "",
			wantOK:     false,
			wantErr:    ErrEmptyKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New()
			tt.setup(s)

			stored, err := s.SetIfAbsent(tt.key, tt.value)

			assertError(t, err, tt.wantErr)

			if stored != tt.wantStored {
				t.Errorf("SetIfAbsent(%q) stored: got %t want %t", tt.key, stored, tt.wantStored)
			}

			assertGet(t, s, tt.key, tt.wantValue, tt.wantOK)
		})
	}

	t.Run("key longer than max returns KeyTooLongError", func(t *testing.T) {
		s := New()
		key := strings.Repeat("a", MaxKeyLen+1)

		stored, err := s.SetIfAbsent(key, "value")

		var target *KeyTooLongError

		if !errors.As(err, &target) {
			t.Fatalf("got %v, want *KeyTooLongError", err)
		}

		if stored {
			t.Error("SetIfAbsent stored: got true want false")
		}

		assertGet(t, s, key, "", false)
	})
}
