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

type dataMap map[string]cacheData

// A Store is an in-memory key-value store for strings.
// Use New or NewWithClock to create one.
// It is safe for concurrent use by multiple goroutines.
type Store struct {
	data  dataMap
	clock Clock
	mu    sync.RWMutex
}

// A KeyTooLongError is returned by Set and SetIfAbsent when the key
// is longer than MaxKeyLen.
type KeyTooLongError struct {
	Len int // length of the rejected key, in bytes
	Max int // maximum allowed length, in bytes
}

// Error implements the error interface.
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
// If clock is nil, the Store uses the system clock.
func NewWithClock(clock Clock) *Store {
	if clock == nil {
		clock = &realClock{}
	}

	return &Store{data: make(dataMap), clock: clock}
}

// Set stores value under key, replacing any existing value and resetting its age.
// If the key is invalid, it stores nothing and returns an error that matches
// ErrEmptyKey with errors.Is or *KeyTooLongError with errors.As.
func (s *Store) Set(key, value string) error {
	if err := validateKey(key); err != nil {
		return fmt.Errorf("set: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.setEntry(key, value)

	return nil
}

// Get returns the value stored under key and reports whether the key exists.
// If the key does not exist, it returns "" and false. The boolean distinguishes
// a missing key from a stored empty string.
func (s *Store) Get(key string) (value string, ok bool) {
	entry, ok := s.getEntry(key)

	if !ok {
		return "", false
	}

	return entry.value, true
}

// Delete removes key from the Store. It does nothing if the key does not exist.
func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data, key)
}

// Len returns the number of keys in the Store.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.data)
}

// Age returns the time elapsed since key was last stored and reports whether the
// key exists. If the key does not exist, it returns 0 and false.
func (s *Store) Age(key string) (age time.Duration, ok bool) {
	v, ok := s.getEntry(key)

	if !ok {
		return 0, false
	}

	return s.clock.Now().Sub(v.savedAt), true
}

// SetIfAbsent stores value under key only if the key does not exist, and reports
// whether the value was stored. If the key exists, it returns false and a nil
// error, leaving the current value and its age unchanged.
// If the key is invalid, it returns false and the same errors as Set.
func (s *Store) SetIfAbsent(key, value string) (stored bool, err error) {
	if err := validateKey(key); err != nil {
		return false, fmt.Errorf("set if absent: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[key]; ok {
		return false, nil
	}

	s.setEntry(key, value)

	return true, nil
}

func validateKey(key string) error {
	switch {
	case key == "":
		return ErrEmptyKey
	case len(key) > MaxKeyLen:
		return &KeyTooLongError{
			Len: len(key),
			Max: MaxKeyLen,
		}
	}

	return nil
}

// getEntry retrieves a value from a key.
// The caller must not hold s.mu.
func (s *Store) getEntry(key string) (cacheData, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.data[key]

	return v, ok
}

// setEntry stores value under key with the current time.
// The caller must hold s.mu for writing.
func (s *Store) setEntry(key, value string) {
	data := cacheData{
		value:   value,
		savedAt: s.clock.Now(),
	}

	s.data[key] = data
}
