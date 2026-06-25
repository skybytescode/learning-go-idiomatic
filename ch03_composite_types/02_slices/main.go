package main

import "fmt"

func main() {
	// Slice declaration — NO size specified
	var s []int          // nil slice
	fmt.Println(s == nil, len(s), cap(s)) // true 0 0

	// Slice literal
	s2 := []int{1, 2, 3}
	fmt.Println(s2)

	// make([]T, len, cap) — idiomatic when size known
	s3 := make([]int, 5)
	s4 := make([]int, 0, 10) // len=0 cap=10 — append pattern
	fmt.Println(len(s3), cap(s3))
	fmt.Println(len(s4), cap(s4))

	// append — always use the return value
	var x []int
	x = append(x, 1, 2, 3)
	x = append(x, []int{4, 5}...)
	fmt.Println(x)

	// Capacity doubles (roughly) on growth
	var growth []int
	for i := 0; i < 8; i++ {
		growth = append(growth, i)
		fmt.Printf("len=%d cap=%d\n", len(growth), cap(growth))
	}

	// Slicing — shares underlying array
	a := []int{1, 2, 3, 4, 5}
	b := a[1:3]  // [2 3]
	b[0] = 20
	fmt.Println(a) // [1 20 3 4 5] — a is modified!

	// Three-index slice limits capacity to prevent sharing
	c := a[1:3:3] // cap = 3-1 = 2
	fmt.Println(len(c), cap(c))

	// copy — independent slices
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	n := copy(dst, src)
	fmt.Println(n, dst)
}
