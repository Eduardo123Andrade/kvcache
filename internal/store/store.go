// Package store implements an in-memory key-value store for strings.
package store

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type cacheData struct {
	value   string
	savedAt time.Time
}

// A Store is an in-memory key-value store for strings.
// Use New or NewWithClock to create one.
// It is safe for concurrent use by multiple goroutines.
type Store struct {
	data  map[string]cacheData
	clock Clock
	mu    sync.RWMutex
}

// A KeyTooLongError is returned by Set and SetIfAbsent when the key
// is longer than MaxKeyLen.
type KeyTooLongError struct {
	Len int //length of the rejected key, in bytes
	Max int //the maximum length, in bytes, of the key
}

func (e *KeyTooLongError) Error() string {
	return fmt.Sprintf("store: key too long: %d bytes (max %d)", e.Len, e.Max)
}

// MaxKeyLen is the maximum length of a key, in bytes.
const MaxKeyLen = 250

// ErrEmptyKey is returned by Set and SetIfAbsent when the key is empty.
var ErrEmptyKey = errors.New("store: empty key")

// New returns an empty Store that uses the system clock.
func New() *Store {
	return NewWithClock(&realClock{})
}

// NewWithClock returns an empty Store that uses clock to record when each key
// is stored and to compute the result of Age.
// It is useful in tests, where a fake clock can advance time without waiting.
// The clock must be safe for concurrent use if the Store is shared by multiple
// goroutines.
func NewWithClock(clock Clock) *Store {
	return &Store{data: make(map[string]cacheData), clock: clock}
}

func (s *Store) Set(key, value string) error {
	err := validateKey(key)

	if err != nil {
		return fmt.Errorf("set: %w", err)
	}

	data := cacheData{
		value:   value,
		savedAt: s.clock.Now(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = data

	return nil
}

func (s *Store) Get(key string) (string, bool) {
	entry, ok := getEntry(s, key)

	if !ok {
		return "", false
	}

	return entry.value, true
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data, key)
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.data)
}

func (s *Store) Age(key string) (time.Duration, bool) {
	v, ok := getEntry(s, key)

	if !ok {
		return 0, false
	}

	return s.clock.Now().Sub(v.savedAt), true
}

func (s *Store) SetIfAbsent(key, value string) (bool, error) {
	err := validateKey(key)

	if err != nil {
		return false, fmt.Errorf("set if absent: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.data[key]

	if ok {
		return false, nil
	}

	data := cacheData{
		value:   value,
		savedAt: s.clock.Now(),
	}

	s.data[key] = data

	return true, nil
}

func validateKey(key string) error {
	if key == "" {
		return ErrEmptyKey
	}

	if len(key) > MaxKeyLen {
		return &KeyTooLongError{
			Len: len(key),
			Max: MaxKeyLen,
		}
	}

	return nil
}

func getEntry(s *Store, key string) (cacheData, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.data[key]

	return v, ok
}
