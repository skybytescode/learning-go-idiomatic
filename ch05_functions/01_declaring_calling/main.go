package main

import "fmt"

// Named and optional parameter simulation using a struct
type MathOpts struct {
	Base     int
	Exponent int
}

func MathOp(opts MathOpts) int {
	result := opts.Base
	for i := 1; i < opts.Exponent; i++ {
		result *= opts.Base
	}
	return result
}

// Variadic
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	fmt.Println(MathOp(MathOpts{Base: 2, Exponent: 10}))

	fmt.Println(sum(1, 2, 3, 4, 5))
	nums := []int{1, 2, 3}
	fmt.Println(sum(nums...))
}
