package store

import (
	"testing"
)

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
