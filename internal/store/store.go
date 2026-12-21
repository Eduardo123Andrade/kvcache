package store

import (
	"errors"
	"fmt"
)

type Store struct {
	data map[string]string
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
	return &Store{data: make(map[string]string)}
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

	s.data[key] = value

	return nil
}

func (s *Store) Get(key string) (string, bool) {
	value, ok := s.data[key]

	if !ok {
		return "", false
	}

	return value, true
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

func (s *Store) Len() int {
	return len(s.data)
}
