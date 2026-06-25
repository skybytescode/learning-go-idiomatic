package main

import "fmt"

// Generic data structures

// Stack[T] — type-safe stack
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}

func (s *Stack[T]) Len() int { return len(s.items) }

// Pair[K, V] — generic key-value pair
type Pair[K, V any] struct {
	Key   K
	Value V
}

func NewPair[K, V any](k K, v V) Pair[K, V] {
	return Pair[K, V]{Key: k, Value: v}
}

// Set[T] — generic set using map
type Set[T comparable] struct {
	m map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{m: make(map[T]struct{})}
}

func (s *Set[T]) Add(v T)       { s.m[v] = struct{}{} }
func (s *Set[T]) Contains(v T) bool { _, ok := s.m[v]; return ok }
func (s *Set[T]) Len() int      { return len(s.m) }

func (s *Set[T]) Remove(v T) { delete(s.m, v) }

func main() {
	// Stack usage
	var intStack Stack[int]
	intStack.Push(1)
	intStack.Push(2)
	intStack.Push(3)
	for intStack.Len() > 0 {
		v, _ := intStack.Pop()
		fmt.Print(v, " ")
	}
	fmt.Println()

	var strStack Stack[string]
	strStack.Push("go")
	strStack.Push("generics")
	v, ok := strStack.Pop()
	fmt.Println(v, ok)

	// Pair
	p := NewPair("name", "Alice")
	fmt.Println(p.Key, p.Value)

	p2 := NewPair(1, true)
	fmt.Println(p2.Key, p2.Value)

	// Set
	s := NewSet[string]()
	s.Add("go")
	s.Add("rust")
	s.Add("go") // duplicate
	fmt.Println("len:", s.Len())
	fmt.Println("contains go:", s.Contains("go"))
	s.Remove("rust")
	fmt.Println("contains rust:", s.Contains("rust"))
}
