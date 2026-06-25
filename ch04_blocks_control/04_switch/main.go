package main

import "fmt"

func describe(i interface{}) string {
	// Type switch
	switch v := i.(type) {
	case int:
		return fmt.Sprintf("int: %d", v)
	case string:
		return fmt.Sprintf("string: %q", v)
	case bool:
		return fmt.Sprintf("bool: %t", v)
	default:
		return fmt.Sprintf("other: %T", v)
	}
}

func main() {
	// Expression switch — no fallthrough by default
	x := 3
	switch x {
	case 1, 2:
		fmt.Println("one or two")
	case 3:
		fmt.Println("three")
	default:
		fmt.Println("other")
	}

	// Blank switch — like if-else chain
	switch {
	case x < 0:
		fmt.Println("negative")
	case x == 0:
		fmt.Println("zero")
	case x > 0:
		fmt.Println("positive")
	}

	// Switch with initialization
	switch y := x * 2; {
	case y > 10:
		fmt.Println("big")
	default:
		fmt.Println("small:", y)
	}

	// fallthrough — explicit (rarely used)
	switch x {
	case 3:
		fmt.Println("three")
		fallthrough
	case 4:
		fmt.Println("four (via fallthrough)")
	}

	// Type switch
	for _, v := range []interface{}{42, "hello", true, 3.14} {
		fmt.Println(describe(v))
	}

	// Choosing between if and switch: use switch when
	// comparing one value to many cases. Use if for ranges.
}
