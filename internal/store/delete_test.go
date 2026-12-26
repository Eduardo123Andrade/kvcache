package store

import (
	"testing"
)

func TestDelete(t *testing.T) {
	t.Run("delete removes existing key", func(t *testing.T) {
		key := "test"
		s := New()
		s.Set(key, "message to delete")

		s.Delete(key)

		assertGet(t, s, key, "", false)
	})

	t.Run("delete on missing key does not panic", func(t *testing.T) {
		s := New()
		s.Delete("nope")
		assertGet(t, s, "nope", "", false)
	})
}
