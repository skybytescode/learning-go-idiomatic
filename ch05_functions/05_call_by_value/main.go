// Go Is Call By Value — always passes copies.
package main

import "fmt"

type Person struct{ Name string; Age int }

func incrementAge(p Person) {
	p.Age++ // modifies local copy
}

func incrementAgePtr(p *Person) {
	p.Age++ // modifies original via pointer
}

func appendToSlice(s []int) {
	s = append(s, 99) // local copy of slice header
	fmt.Println("inside:", s)
}

func appendToSlicePtr(s *[]int) {
	*s = append(*s, 99) // modifies original
}

func main() {
	p := Person{"Alice", 30}
	incrementAge(p)
	fmt.Println("after value:", p.Age) // 30 — unchanged

	incrementAgePtr(&p)
	fmt.Println("after ptr:", p.Age) // 31 — changed

	// Slices: the header is copied, but content is shared
	s := []int{1, 2, 3}
	appendToSlice(s)
	fmt.Println("after append (value):", s) // [1 2 3] — unchanged (new backing array in callee)

	appendToSlicePtr(&s)
	fmt.Println("after append (ptr):", s) // [1 2 3 99]

	// Maps and channels are reference types — always shared
	m := map[string]int{}
	addToMap(m, "key", 42)
	fmt.Println("map:", m) // map[key:42]
}

func addToMap(m map[string]int, k string, v int) {
	m[k] = v // modifies original — maps are reference types
}
