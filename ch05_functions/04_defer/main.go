package main

import (
	"fmt"
	"os"
)

func readFile(name string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close() // always runs, even on error/panic

	// Read from f...
	fmt.Println("reading", name)
	return nil
}

// Defer with a loop — capture loop variable correctly
func deferLoop() {
	for i := 0; i < 3; i++ {
		i := i // capture
		defer func() {
			fmt.Println("deferred:", i)
		}()
	}
}

// Defer evaluates arguments immediately
func deferArgs() {
	x := 10
	defer fmt.Println("deferred x:", x) // captures x=10 now
	x = 20
	fmt.Println("current x:", x) // 20
}

// Defer modifies named return values
func deferReturn() (result int) {
	defer func() {
		result++ // modifies the named return
	}()
	return 10 // result = 10, then defer makes it 11
}

func main() {
	_ = readFile("/etc/hostname")

	deferArgs()
	// deferLoop() // would print 2, 1, 0 (LIFO)

	fmt.Println("deferReturn:", deferReturn()) // 11
}
