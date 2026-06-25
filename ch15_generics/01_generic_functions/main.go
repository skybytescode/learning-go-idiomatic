package main

import "fmt"

// Generics reduce repetitive code and increase type safety.
// Available since Go 1.18.

// Generic function — works for any ordered type
func Min[T int | float64 | string](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// Generic function with constraint from constraints package
// Using a local constraint definition
type Number interface {
	int | int8 | int16 | int32 | int64 |
		float32 | float64
}

func Sum[T Number](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

// Generic Map, Filter, Reduce
func Map[T, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

func Filter[T any](s []T, pred func(T) bool) []T {
	var result []T
	for _, v := range s {
		if pred(v) {
			result = append(result, v)
		}
	}
	return result
}

func Reduce[T, U any](s []T, init U, f func(U, T) U) U {
	result := init
	for _, v := range s {
		result = f(result, v)
	}
	return result
}

func main() {
	fmt.Println(Min(3, 5))       // 3
	fmt.Println(Min(3.14, 2.71)) // 2.71
	fmt.Println(Min("b", "a"))   // a

	fmt.Println(Sum([]int{1, 2, 3, 4, 5}))         // 15
	fmt.Println(Sum([]float64{1.1, 2.2, 3.3}))      // ~6.6

	nums := []int{1, 2, 3, 4, 5}
	doubled := Map(nums, func(n int) int { return n * 2 })
	fmt.Println(doubled)

	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println(evens)

	total := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	fmt.Println(total)

	// Type inference — compiler infers T
	words := []string{"hello", "world", "go"}
	upper := Map(words, func(s string) string {
		result := make([]byte, len(s))
		for i, c := range s {
			if c >= 'a' && c <= 'z' {
				result[i] = byte(c - 32)
			} else {
				result[i] = byte(c)
			}
		}
		return string(result)
	})
	fmt.Println(upper)
}
