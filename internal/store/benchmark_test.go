package store

import (
	"fmt"
	"testing"
)

func BenchmarkGet(b *testing.B) {
	tests := []struct {
		name string
		key  string
	}{
		{
			name: "existing key",
			key:  "key",
		}, {
			name: "missing key",
			key:  "missing-key",
		},
	}

	for _, bt := range tests {
		b.Run(bt.name, func(b *testing.B) {
			s := New()

			err := s.Set("key", "value")
			assertError(b, err, nil)

			for b.Loop() {
				s.Get(bt.key)
			}
		})
	}
}

func BenchmarkSet(b *testing.B) {
	tests := []struct {
		name string
		run  func(b *testing.B, s *Store)
	}{
		{
			name: "same key same value",
			run: func(b *testing.B, s *Store) {
				key := "key"
				value := "value"

				for b.Loop() {
					err := s.Set(key, value)

					if err != nil {
						b.Fatalf("Set(%q): got %v, want %v", key, err, nil)
					}
				}
			},
		},
		{
			name: "same key different value",
			run: func(b *testing.B, s *Store) {
				key := "key"
				v1 := "value-1"
				v2 := "value-2"

				for b.Loop() {
					err := s.Set(key, v1)

					if err != nil {
						b.Fatalf("Set(%q): got %v, want %v", key, err, nil)
					}

					v1, v2 = v2, v1
				}
			},
		},
		{
			name: "new key",
			run: func(b *testing.B, s *Store) {
				counter := 1
				v := "value"

				for b.Loop() {
					k := fmt.Sprintf("key-%d", counter)
					err := s.Set(k, v)

					if err != nil {
						b.Fatalf("Set(%q): got %v, want %v", k, err, nil)
					}

					counter++
				}
			},
		},
		{
			name: "empty key",
			run: func(b *testing.B, s *Store) {
				v := "value"
				for b.Loop() {
					err := s.Set("", v)

					if err == nil {
						b.Fatalf("Set(%q): got %v, want %v", "", nil, ErrEmptyKey)
					}
				}
			},
		},
		{
			name: "build key only",
			run: func(b *testing.B, s *Store) {
				counter := 1

				for b.Loop() {
					_ = fmt.Sprintf("key-%d", counter)
					counter++
				}
			},
		},
	}

	for _, bt := range tests {
		b.Run(bt.name, func(b *testing.B) {
			bt.run(b, New())
		})
	}
}

func BenchmarkGetParallel(b *testing.B) {
	s := New()
	k := "key"
	err := s.Set(k, "value")

	assertError(b, err, nil)

	b.RunParallel(func(p *testing.PB) {
		for p.Next() {
			s.Get(k)
		}
	})
}
