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

func TestKeyErrorMessages(t *testing.T) {
	s := New()
	longKey := strings.Repeat("a", MaxKeyLen+1)

	set := func(key string) error {
		return s.Set(key, "value")
	}
	setIfAbsent := func(key string) error {
		_, err := s.SetIfAbsent(key, "value")
		return err
	}

	tests := []struct {
		name string
		call func(key string) error
		key  string
		want string
	}{
		{"set with empty key", set, "", "set: store: empty key"},
		{"set with long key", set, longKey, "set: store: key too long: 251 bytes (max 250)"},
		{"set if absent with empty key", setIfAbsent, "", "set if absent: store: empty key"},
		{"set if absent with long key", setIfAbsent, longKey, "set if absent: store: key too long: 251 bytes (max 250)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call(tt.key)

			if err == nil {
				t.Fatal("got nil, want an error")
			}

			if err.Error() != tt.want {
				t.Errorf("message: got %q, want %q", err.Error(), tt.want)
			}
		})
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(s *Store)
		key       string
		wantValue string
		wantOK    bool
	}{
		{
			name: "get returns the value saved by set",
			setup: func(s *Store) {
				s.Set("lang", "go")
			},
			key:       "lang",
			wantValue: "go",
			wantOK:    true,
		},
		{
			name:      "get on missing key returns empty and false",
			setup:     func(s *Store) {},
			key:       "nope",
			wantValue: "",
			wantOK:    false,
		},
		{
			name: "get on key set to empty string returns empty and true",
			setup: func(s *Store) {
				s.Set("empty", "")
			},
			key:       "empty",
			wantValue: "",
			wantOK:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New()
			tt.setup(s)

			assertGet(t, s, tt.key, tt.wantValue, tt.wantOK)
		})
	}
}

func TestDelete(t *testing.T) {
	t.Run("delete removes existing key", func(t *testing.T) {
		key := "test"
		s := New()
		s.Set(key, "message to delete")

		s.Delete(key)

		assertGet(t, s, key, "", false)
	})

	t.Run("delete on missing key does not panic", func(t *testing.T) {
		s := New()
		s.Delete("nope")
		assertGet(t, s, "nope", "", false)
	})
}

func TestLen(t *testing.T) {
	tests := []struct {
		name  string
		setup func(s *Store)
		want  int
	}{
		{
			name:  "empty store has zero keys",
			setup: func(s *Store) {},
			want:  0,
		},
		{
			name: "different keys are counted separately",
			setup: func(s *Store) {
				s.Set("key1", "value1")
				s.Set("key2", "value2")
			},
			want: 2,
		},
		{
			name: "overwriting a key does not increase len",
			setup: func(s *Store) {
				s.Set("key1", "value1")
				s.Set("key1", "value2")
			},
			want: 1,
		},
		{
			name: "delete decreases len",
			setup: func(s *Store) {
				s.Set("key1", "value1")
				s.Set("key2", "value2")
				s.Delete("key1")
			},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			s := New()
			tt.setup(s)

			got := s.Len()

			if got != tt.want {
				t.Errorf("Len(): got %d want %d", got, tt.want)
			}
		})
	}
}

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
