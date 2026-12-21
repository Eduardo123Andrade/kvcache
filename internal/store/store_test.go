package store

import (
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

	if got != wantErr {
		t.Fatalf("error: got %v, want %v", got, wantErr)
	}
}
