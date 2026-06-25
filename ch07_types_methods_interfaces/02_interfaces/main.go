package main

import (
	"fmt"
	"math"
)

// Interface — implicitly satisfied (duck typing)
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct{ Width, Height float64 }
type Circle struct{ Radius float64 }

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }
func (c Circle) Area() float64         { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64    { return 2 * math.Pi * c.Radius }

func printShape(s Shape) {
	fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

// Accept interfaces, return structs — idiomatic
type Storer interface {
	Store(key, value string) error
	Load(key string) (string, bool)
}

type MemStore struct{ m map[string]string }

func NewMemStore() *MemStore { return &MemStore{m: make(map[string]string)} }
func (s *MemStore) Store(k, v string) error { s.m[k] = v; return nil }
func (s *MemStore) Load(k string) (string, bool) { v, ok := s.m[k]; return v, ok }

// Interface embedding
type ReadWriter interface {
	fmt.Stringer
	Write(p []byte) (n int, err error)
}

func main() {
	shapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 5},
	}
	for _, s := range shapes {
		printShape(s)
	}

	// Interfaces and nil — beware!
	var s Shape
	fmt.Println(s == nil) // true — nil interface

	var c *Circle = nil
	// s = c  // s is now non-nil interface holding nil pointer!
	// fmt.Println(s == nil) // false — interface has type *Circle

	// Empty interface — use sparingly
	var any interface{}
	any = 42
	any = "hello"
	fmt.Println(any)

	// Type assertion
	if str, ok := any.(string); ok {
		fmt.Println("string:", str)
	}

	store := NewMemStore()
	store.Store("key", "value")
	v, ok := store.Load("key")
	fmt.Println(v, ok)

	_ = c
	_ = s
}
