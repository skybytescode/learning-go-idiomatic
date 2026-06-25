package main

import (
	"fmt"
	"strconv"
)

func classify(n int) string {
	if n < 0 {
		return "negative"
	} else if n == 0 {
		return "zero"
	} else {
		return "positive"
	}
}

func main() {
	// Idiomatic if: scoped initialization
	if n, err := strconv.Atoi("42"); err == nil {
		fmt.Println("parsed:", n)
	} else {
		fmt.Println("error:", err)
	}
	// n and err not accessible here — scoped to if/else

	// Don't use else after return (simplifies control flow)
	for _, v := range []int{-1, 0, 5} {
		fmt.Println(classify(v))
	}

	// No parentheses around condition — Go style
	x := 10
	if x > 5 {
		fmt.Println("x > 5")
	}
}
