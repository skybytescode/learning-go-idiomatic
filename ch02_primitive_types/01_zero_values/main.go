package main

import "fmt"

func main() {
	// Zero values — every type has a default zero value.
	var i int
	var f float64
	var b bool
	var s string
	var p *int

	fmt.Printf("int:     %v\n", i)    // 0
	fmt.Printf("float64: %v\n", f)    // 0
	fmt.Printf("bool:    %v\n", b)    // false
	fmt.Printf("string:  %q\n", s)    // ""
	fmt.Printf("*int:    %v\n", p)    // <nil>

	// Zero value usefulness: no uninitialized memory surprises.
	var count int
	count++
	fmt.Println("count:", count) // 1 — safely incremented
}
