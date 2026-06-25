// GoTooling demonstrates key go command usage.
// go build   — compile the package
// go run     — compile and run
// go fmt     — format code (via gofmt)
// go vet     — report suspicious constructs
// go lint    — style suggestions (requires golint)
// go test    — run tests
// go mod tidy — add/remove module dependencies
package main

import "fmt"

func add(a, b int) int { return a + b }

func main() {
	fmt.Println(add(3, 4))

	// Makefile pattern — idiomatic Go projects use a Makefile:
	// .PHONY: build test lint vet fmt
	// build:
	//     go build ./...
	// test:
	//     go test ./...
	// lint:
	//     golint ./...
	// vet:
	//     go vet ./...
	// fmt:
	//     go fmt ./...
}
