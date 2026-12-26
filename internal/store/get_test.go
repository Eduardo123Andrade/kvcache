package store

import (
	"testing"
)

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
