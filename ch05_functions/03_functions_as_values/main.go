package main

import (
	"fmt"
	"sort"
)

// Function type declaration
type Transformer func(int) int

func apply(nums []int, fn Transformer) []int {
	result := make([]int, len(nums))
	for i, n := range nums {
		result[i] = fn(n)
	}
	return result
}

// Returning functions
func multiplier(factor int) func(int) int {
	return func(n int) int {
		return n * factor
	}
}

// Closures capture variables
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5}

	doubled := apply(nums, func(n int) int { return n * 2 })
	fmt.Println(doubled)

	triple := multiplier(3)
	fmt.Println(triple(7))

	counter := makeCounter()
	fmt.Println(counter(), counter(), counter())

	// Passing functions as parameters — sort example
	people := []struct{ Name string; Age int }{
		{"Alice", 30}, {"Bob", 25}, {"Carol", 35},
	}
	sort.Slice(people, func(i, j int) bool {
		return people[i].Age < people[j].Age
	})
	fmt.Println(people)
}
