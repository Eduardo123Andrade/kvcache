package store_test

import (
	"fmt"
	"time"

	"github.com/Eduardo123Andrade/kvcache/internal/store"
)

func Example() {
	s := store.New()

	err := s.Set("lang", "go")

	if err != nil {
		fmt.Println(err)
		return
	}

	got, ok := s.Get("lang")
	fmt.Printf("value: %q, ok: %t\n", got, ok)

	s.Delete("lang")
	fmt.Println("keys:", s.Len())

	// Output:
	// value: "go", ok: true
	// keys: 0
}

func ExampleStore_Get() {
	s := store.New()
	err := s.Set("lang", "go")

	if err != nil {
		fmt.Printf("Set('lang'): %v", err)
		return
	}

	got, ok := s.Get("lang")

	fmt.Printf("value: %q, ok: %t\n", got, ok)

	got, ok = s.Get("non-key")
	fmt.Printf("value: %q, ok: %t\n", got, ok)

	// Output:
	// value: "go", ok: true
	// value: "", ok: false
}

func ExampleStore_SetIfAbsent() {
	s := store.New()

	stored, err := s.SetIfAbsent("lang", "go")

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("stored: %t\n", stored)

	stored, err = s.SetIfAbsent("lang", "js")

	if err != nil {
		fmt.Println(err)
		return
	}

	got, _ := s.Get("lang")
	fmt.Printf("stored: %t, value: %q\n", stored, got)

	// Output:
	// stored: true
	// stored: false, value: "go"
}

func ExampleStore_Age() {
	s := store.New()

	err := s.Set("lang", "go")

	if err != nil {
		fmt.Println(err)
		return
	}

	age, ok := s.Age("lang")
	fmt.Printf("less than a minute: %t, ok: %t\n", age < time.Minute, ok)

	// Output:
	// less than a minute: true, ok: true
}
