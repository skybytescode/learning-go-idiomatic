// Arrays — Too Rigid to Use Directly
// Bodner explains arrays exist mainly as the backing for slices.
package main

import "fmt"

func main() {
	// Array declaration — size is part of the type
	var a [3]int
	fmt.Println(a) // [0 0 0]

	// Array literal
	b := [3]int{10, 20, 30}
	fmt.Println(b)

	// [...] infers size
	c := [...]string{"Alice", "Bob", "Charlie"}
	fmt.Println(len(c), c)

	// Arrays are comparable
	d := [3]int{10, 20, 30}
	fmt.Println(b == d) // true

	// Arrays are values — assignment copies the whole array
	e := b
	e[0] = 999
	fmt.Println(b[0], e[0]) // 10 999 — independent copies

	// Multidimensional
	var grid [3][3]int
	grid[1][1] = 5
	for _, row := range grid {
		fmt.Println(row)
	}
}
