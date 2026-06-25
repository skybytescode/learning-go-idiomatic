package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	// Strings are immutable byte sequences (not character sequences).
	s := "Hello, 世界"
	fmt.Println(len(s))                    // byte count, not rune count
	fmt.Println(utf8.RuneCountInString(s)) // rune count

	// Iterating by byte — gives bytes
	for i := 0; i < len(s); i++ {
		fmt.Printf("%d: %x\n", i, s[i])
	}

	// Iterating by rune — idiomatic
	for i, r := range s {
		fmt.Printf("%d: %c (%d)\n", i, r, r)
	}

	// String to []byte and []rune
	bs := []byte(s)
	rs := []rune(s)
	fmt.Println(len(bs), len(rs))

	// strings package — idiomatic string ops
	fmt.Println(strings.Contains(s, "世"))
	fmt.Println(strings.ToUpper("hello"))
	fmt.Println(strings.TrimSpace("  hi  "))
	fmt.Println(strings.Split("a,b,c", ","))
	fmt.Println(strings.Join([]string{"a","b","c"}, "-"))
	fmt.Println(strings.HasPrefix(s, "Hello"))
	fmt.Println(strings.Count(s, "l"))

	// Builder — efficient string concatenation
	var sb strings.Builder
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&sb, "item%d ", i)
	}
	fmt.Println(sb.String())
}
