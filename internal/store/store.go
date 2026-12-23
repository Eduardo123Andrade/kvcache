package store

import (
	"errors"
	"fmt"
	"time"
)

type CacheData struct {
	value  string
	saveAt time.Time
}

type Store struct {
	data  map[string]CacheData
	clock Clock
}

type KeyTooLongError struct {
	Len int
	Max int
}

func (e *KeyTooLongError) Error() string {
	return fmt.Sprintf("store: key too long: %d bytes (max %d)", e.Len, e.Max)
}

const MaxKeyLen = 250

var ErrEmptyKey = errors.New("store: empty key")

func New() *Store {
	return NewWithClock(&realClock{})
}

func NewWithClock(clock Clock) *Store {
	return &Store{data: make(map[string]CacheData), clock: clock}
}

func (s *Store) Set(key, value string) error {
	if key == "" {
		return fmt.Errorf("set %q: %w", key, ErrEmptyKey)
	}

	if len(key) > MaxKeyLen {
		return &KeyTooLongError{
			Len: len(key),
			Max: MaxKeyLen,
		}
	}

	s.data[key] = CacheData{
		value:  value,
		saveAt: s.clock.Now(),
	}

	return nil
}

func (s *Store) Get(key string) (string, bool) {
	entry, ok := s.data[key]

	if !ok {
		return "", false
	}

	return entry.value, true
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

func (s *Store) Len() int {
	return len(s.data)
}

func (s *Store) Age(key string) (time.Duration, bool) {
	v, ok := s.data[key]

	if !ok {
		return 0, false
	}

	return s.clock.Now().Sub(v.saveAt), true
}
