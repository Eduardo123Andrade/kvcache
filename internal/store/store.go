package store

import "errors"

type Store struct {
	data map[string]string
}

var ErrEmptyKey = errors.New("store: empty key")

func New() *Store {
	return &Store{data: make(map[string]string)}
}

func (s *Store) Set(key, value string) error {
	if key == "" {
		return ErrEmptyKey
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
