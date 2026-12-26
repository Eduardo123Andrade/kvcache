package store

import "testing"

func BenchmarkGet(b *testing.B) {
	s := New()
	key := "key"
	value := "value"
	err := s.Set(key, value)

	if err != nil {
		b.Fatalf("Set(%q): got %v, want %v", key, err, nil)
	}

	for b.Loop() {
		s.Get(key)
	}
}

func BenchmarkSet(b *testing.B) {
	s := New()
	key := "key"
	value := "value"

	for b.Loop() {

		err := s.Set(key, value)

		if err != nil {
			b.Fatalf("Set(%q): got %v, want %v", key, err, nil)
		}

	}
}
