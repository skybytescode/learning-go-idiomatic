package main

import "fmt"

// Package-level must use var (or const), not :=
var packageVar = "I am package-level"

func main() {
	// var declaration — explicit type
	var x int = 10
	var y = 20      // type inferred
	var z int       // zero value

	fmt.Println(x, y, z)

	// Short declaration — idiomatic inside functions
	a := 10
	b := "hello"
	c, d := 1, 2 // multiple assignment

	fmt.Println(a, b, c, d)

	// var is preferred when:
	// 1. Initializing to zero value: var count int
	// 2. Assigning untyped constant to specific type
	// 3. Package-level declarations

	// := is preferred when:
	// 1. Inside functions — idiomatic and concise
	// 2. Multiple return values

	// WRONG patterns (avoid):
	// var x = 10  // prefer x := 10
	// x := int(0) // prefer var x int

	fmt.Println(packageVar)
}
