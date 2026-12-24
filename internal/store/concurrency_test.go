package store

import (
	"fmt"
	"sync"
	"testing"
)

func TestConcurrentSetKeepsAllKeys(t *testing.T) {
	wantedCount := 100
	s := New()

	var wg sync.WaitGroup
	wg.Add(wantedCount)

	for i := range wantedCount {
		go func() {
			defer wg.Done()

			key := fmt.Sprintf("key-%d", i)
			value := fmt.Sprintf("value-%d", i)

			err := s.Set(key, value)

			if err != nil {
				t.Errorf("Set(%q) got: %v", key, err)
			}

			s.Get(key)
		}()
	}
	wg.Wait()

	c := s.Len()

	if c != wantedCount {
		t.Errorf("concurrency count: got %d, want %d", c, wantedCount)
	}
}

// Results are ignored on purpose: this test only looks for data races,
// so it is only useful with go test -race.
func TestConcurrentAccessHasNoDataRace(t *testing.T) {
	goroutines := 100
	s := New()

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := range goroutines {
		go func() {
			defer wg.Done()

			key := fmt.Sprintf("key-%d", i)

			err := s.Set(key, "value")

			if err != nil {
				t.Errorf("Set(%q) got: %v", key, err)
			}

			s.Get(key)
			s.Age(key)
			s.Len()
			s.Delete(key)
		}()
	}
	wg.Wait()
}
