// Package greeting provides idiomatic Go package documentation.
//
// Every exported symbol should have a doc comment starting with
// the symbol name. The package comment appears at the top.
// Run: go doc ./... to view documentation.
package main

import "fmt"

// Greeting returns a greeting for the given name.
// It panics if name is empty.
func Greeting(name string) string {
	if name == "" {
		panic("name cannot be empty")
	}
	return "Hello, " + name + "!"
}

// DefaultGreeting is the greeting used when no name is provided.
const DefaultGreeting = "Hello, World!"

func main() {
	fmt.Println(Greeting("Gopher"))
	fmt.Println(DefaultGreeting)

	// go doc conventions:
	// - Start with the function/type name
	// - First sentence is the short description (shown in index)
	// - Use complete sentences
	// - Document all exported symbols
}
