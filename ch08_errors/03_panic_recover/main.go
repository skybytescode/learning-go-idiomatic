package main

import (
	"errors"
	"fmt"
)

// panic — for unrecoverable states, programming errors
// Never use panic for expected error conditions.

func mustPositive(n int) int {
	if n <= 0 {
		panic(fmt.Sprintf("expected positive, got %d", n))
	}
	return n
}

// recover — only inside a deferred function
func safeRun(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered panic: %v", r)
		}
	}()
	fn()
	return nil
}

// Getting a stack trace — use runtime/debug
func main() {
	fmt.Println(mustPositive(5))

	err := safeRun(func() {
		mustPositive(-1)
	})
	fmt.Println("recovered:", err)

	// panic with error
	err2 := safeRun(func() {
		panic(errors.New("something went wrong"))
	})
	fmt.Println(err2)

	// Idiomatic: use panic only for:
	// 1. Truly unrecoverable state (nil ptr in Must-style functions)
	// 2. Programming errors (index out of bounds caught by Go runtime)
	// NEVER: for expected errors like file not found
}
