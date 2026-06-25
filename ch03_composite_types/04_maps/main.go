package main

import (
	"fmt"
	"sort"
)

func main() {
	// Map declaration
	var m map[string]int // nil map — READ only
	fmt.Println(m == nil, len(m))

	// Make a writable map
	scores := make(map[string]int)
	scores["Alice"] = 95
	scores["Bob"] = 87
	scores["Charlie"] = 92

	// Map literal
	colors := map[string]string{
		"red":   "#FF0000",
		"green": "#00FF00",
		"blue":  "#0000FF",
	}
	fmt.Println(colors)

	// Comma-ok idiom — distinguish missing from zero
	v, ok := scores["Alice"]
	fmt.Println(v, ok) // 95 true

	v2, ok2 := scores["Dave"]
	fmt.Println(v2, ok2) // 0 false

	// Delete
	delete(scores, "Bob")
	fmt.Println(scores)

	// Maps as sets
	seen := map[string]bool{}
	words := []string{"go", "is", "fun", "go", "is", "great"}
	for _, w := range words {
		seen[w] = true
	}
	fmt.Println(seen)

	// Deterministic iteration (map order is random)
	keys := make([]string, 0, len(scores))
	for k := range scores {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s: %d\n", k, scores[k])
	}
}
