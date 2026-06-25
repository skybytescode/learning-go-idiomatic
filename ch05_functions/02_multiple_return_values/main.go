package main

import (
	"errors"
	"fmt"
)

// Multiple return values are idiomatic for (result, error)
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// Named return values — document what's returned
func minMax(nums []int) (min, max int) {
	min, max = nums[0], nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return // bare return uses named values
}

// Multiple return values are NOT tuples
// They can't be passed directly to another function
// that expects multiple params — assign to vars first.

func main() {
	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Printf("%.4f\n", result)
	}

	_, err2 := divide(1, 0)
	fmt.Println(err2)

	min, max := minMax([]int{3, 1, 4, 1, 5, 9, 2, 6})
	fmt.Println(min, max)

	// Ignoring return values with _
	fmt.Println(divide(10, 3)) // prints both values
}
