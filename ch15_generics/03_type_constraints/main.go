package main

import (
	"fmt"
	"strings"
)

// Type constraints — specify what operations T supports

// Ordered — types that support < > <= >=
type Ordered interface {
	int | int8 | int16 | int32 | int64 |
		uint | uint8 | uint16 | uint32 | uint64 |
		float32 | float64 |
		string
}

func Max[T Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Clamp[T Ordered](val, min, max T) T {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}

// Constraint with methods
type Stringer interface {
	String() string
}

func PrintAll[T Stringer](items []T) {
	for _, item := range items {
		fmt.Println(item.String())
	}
}

type Color int

const (
	Red Color = iota
	Green
	Blue
)

func (c Color) String() string {
	return [...]string{"Red", "Green", "Blue"}[c]
}

// Type lists limit constants and implementations
type SignedInteger interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// ~ means "underlying type is" — allows named types over int
type MyInt int

func Double[T SignedInteger](n T) T { return n * 2 }

// Idiomatic generics — avoid over-engineering
func Contains[T comparable](slice []T, item T) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

func Keys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func main() {
	fmt.Println(Max(3, 7))
	fmt.Println(Max("apple", "banana"))
	fmt.Println(Clamp(15, 0, 10))  // 10
	fmt.Println(Clamp(-5, 0, 10))  // 0
	fmt.Println(Clamp(5, 0, 10))   // 5

	PrintAll([]Color{Red, Green, Blue})

	var x MyInt = 5
	fmt.Println(Double(x)) // 10

	fmt.Println(Contains([]string{"go", "rust", "zig"}, "go"))
	fmt.Println(Contains([]int{1, 2, 3}, 5))

	m := map[string]int{"a": 1, "b": 2, "c": 3}
	keys := Keys(m)
	fmt.Println(strings.Join(func() []string {
		s := make([]string, len(keys))
		for i, k := range keys { s[i] = k }
		return s
	}(), ","))
}
