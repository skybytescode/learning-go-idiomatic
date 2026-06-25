// MakefilePattern: idiomatic project layout and Makefile targets.
// A real project would have:
//   cmd/       — main packages
//   internal/  — private packages
//   pkg/       — public packages
//   Makefile   — build automation
package main

import "fmt"

func main() {
	fmt.Println("Standard Go project layout: cmd/, internal/, pkg/")
}
