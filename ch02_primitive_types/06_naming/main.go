package main

import "fmt"

// Idiomatic Go naming conventions:
// - Short names for short-lived vars: i, k, v, ok, err, buf
// - Longer names for wider scope
// - MixedCaps (camelCase), not snake_case
// - Acronyms stay uppercase: URL, HTTP, ID
// - Single-method interfaces named by method + "er": Reader, Writer, Stringer

// Good: short, clear
func process(items []string) error {
	for i, item := range items {
		fmt.Printf("[%d] %s\n", i, item)
	}
	return nil
}

// Bad: overly verbose (avoid)
// func processItemsAndPrintToStdout(itemList []string) error

// Naming rules from the book:
// - Don't use _ in names (except blank identifier)
// - Exported names begin with uppercase
// - Package name is part of the API: bytes.Buffer, not bytes.BytesBuffer

func main() {
	_ = process([]string{"a", "b", "c"})

	// The blank identifier — explicitly ignore values
	m := map[string]int{"a": 1, "b": 2}
	for k, _ := range m { // or just: for k := range m
		fmt.Println(k)
	}
}
