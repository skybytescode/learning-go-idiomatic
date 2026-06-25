package main

import "fmt"

func main() {
	// Pointer basics
	x := 10
	p := &x        // & takes address
	fmt.Println(p) // memory address
	fmt.Println(*p) // 10 — dereference

	*p = 20
	fmt.Println(x) // 20 — x changed through pointer

	// new() allocates and returns pointer
	q := new(int)
	*q = 42
	fmt.Println(*q)

	// nil pointer
	var r *int
	fmt.Println(r == nil) // true
	// *r would panic

	// Pointer to struct
	type Point struct{ X, Y int }
	pt := &Point{1, 2}
	pt.X = 10 // auto-dereference: (*pt).X = 10
	fmt.Println(*pt)
}
