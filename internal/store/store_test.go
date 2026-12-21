package store

import (
	"testing"
)

func TestStore(t *testing.T) {
	t.Run("get returns the value saved by set", func(t *testing.T) {
		s := New()
		s.Set("lang", "go")

		assertGet(t, s, "lang", "go", true)
	})

	t.Run("get on missing key returns empty and false", func(t *testing.T) {
		s := New()

		assertGet(t, s, "nope", "", false)
	})

	t.Run("get on key set to empty string returns empty and true", func(t *testing.T) {
		s := New()
		s.Set("empty", "")

		assertGet(t, s, "empty", "", true)
	})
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
