package main

import (
	"fmt"
	"strings"
)

// Concatenation methods — benchmark to compare
func ConcatPlus(strs []string) string {
	result := ""
	for _, s := range strs {
		result += s
	}
	return result
}

func ConcatBuilder(strs []string) string {
	var sb strings.Builder
	for _, s := range strs {
		sb.WriteString(s)
	}
	return sb.String()
}

func ConcatJoin(strs []string) string {
	return strings.Join(strs, "")
}

func main() {
	words := []string{"Go", "is", "fast", "and", "fun"}
	fmt.Println(ConcatPlus(words))
	fmt.Println(ConcatBuilder(words))
	fmt.Println(ConcatJoin(words))

	// Run benchmarks:
	// go test -bench=. -benchmem ./ch13.../02_benchmarks/
}
