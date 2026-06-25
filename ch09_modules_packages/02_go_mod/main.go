// go.mod and module management.
package main

import "fmt"

// go.mod example:
//   module github.com/myorg/myapp
//
//   go 1.21
//
//   require (
//       github.com/some/dep v1.2.3
//       golang.org/x/tools v0.1.0
//   )
//
// Commands:
//   go mod init github.com/myorg/myapp  — create go.mod
//   go mod tidy                          — add missing, remove unused
//   go get github.com/pkg@v1.2.3        — add/upgrade dep
//   go get github.com/pkg@latest        — latest version
//   go mod vendor                        — copy deps to vendor/
//   go list -m all                       — list all modules

// Minimum Version Selection (MVS):
// Go picks the MINIMUM version that satisfies all requirements.
// This makes builds reproducible without a lock file.

func main() {
	fmt.Println("See go.mod for module declarations")
	fmt.Println("Minimum Version Selection: reproducible builds")
}
