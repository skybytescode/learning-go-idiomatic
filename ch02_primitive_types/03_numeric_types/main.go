package main

import (
	"fmt"
	"math"
	"math/bits"
)

func main() {
	// Integer types and sizes
	fmt.Println("int size:", bits.UintSize) // 32 or 64

	// Avoid byte/int mismatch: use explicit types
	var b byte = 255 // uint8
	var i8 int8 = 127

	fmt.Println(b, i8)

	// Integer operators
	fmt.Println(7 / 2)   // 3 — integer division truncates
	fmt.Println(7 % 2)   // 1
	fmt.Println(7.0 / 2) // 3.5 — float division

	// Bit operations
	fmt.Printf("%b & %b = %b\n", 0b1100, 0b1010, 0b1100&0b1010)
	fmt.Printf("%b | %b = %b\n", 0b1100, 0b1010, 0b1100|0b1010)
	fmt.Printf("%b ^ %b = %b\n", 0b1100, 0b1010, 0b1100^0b1010)
	fmt.Printf("%b << 1 = %b\n", 0b0001, 0b0001<<1)

	// Float special values
	fmt.Println(math.IsNaN(math.NaN()))
	fmt.Println(math.IsInf(math.Inf(1), 1))

	// Explicit type conversion — Go has NO implicit conversions
	var x int = 10
	var y float64 = float64(x) * 1.5
	fmt.Println(y)
}
