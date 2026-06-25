package main

import (
	"errors"
	"fmt"
)

// Sentinel errors — predefined, compared with ==
var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
)

func findItem(id int) (string, error) {
	items := map[int]string{1: "apple", 2: "banana"}
	v, ok := items[id]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

// Errors are values — returned, not thrown
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

func main() {
	// Always check errors — idiomatic Go
	item, err := findItem(1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", item)

	_, err = findItem(99)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("item not found")
	}

	result, err := divide(10, 0)
	fmt.Println(result, err)
}
