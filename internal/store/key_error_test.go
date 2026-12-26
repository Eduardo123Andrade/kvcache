package store

import (
	"strings"
	"testing"
)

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
