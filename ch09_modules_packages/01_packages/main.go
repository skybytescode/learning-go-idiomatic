// Packages: the unit of encapsulation in Go.
package main

import (
	"fmt"
	"math/rand"

	// Overriding a package name
	mfmt "fmt"
)

// Package naming conventions:
// - Short, lowercase, no underscores
// - Package name matches directory name
// - Don't repeat: bytes.Buffer not bytes.BytesBuffer
// - util, common, base are bad names — too generic

func main() {
	fmt.Println("hello from main package")
	mfmt.Println("using renamed import") // same as fmt

	// Import paths: module/path/to/package
	// go.mod declares the module root:
	//   module github.com/myorg/myapp
	// Then: import "github.com/myorg/myapp/internal/auth"

	// _ blank import for side effects only
	// import _ "image/png"  registers PNG decoder

	// The internal package — restricted access
	// Packages under internal/ can only be imported by
	// code rooted at the parent of internal/.

	fmt.Println("random:", rand.Intn(100))
}
