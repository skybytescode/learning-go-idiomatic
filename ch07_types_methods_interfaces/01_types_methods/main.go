package main

import (
	"fmt"
	"math"
)

// Named type — not inheritance, just a new type
type Celsius float64
type Fahrenheit float64

func (c Celsius) ToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

func (f Fahrenheit) ToCelsius() Celsius {
	return Celsius((f - 32) * 5 / 9)
}

// iota for enumerations — idiomatic
type Direction int

const (
	North Direction = iota
	South
	East
	West
)

func (d Direction) String() string {
	return [...]string{"North","South","East","West"}[d]
}

// Method sets: value receiver vs pointer receiver
type Circle struct{ Radius float64 }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c *Circle) Scale(f float64)   { c.Radius *= f }

func main() {
	boiling := Celsius(100)
	fmt.Printf("%.1f°C = %.1f°F\n", boiling, boiling.ToFahrenheit())

	fmt.Println(North, South, East, West)

	c := Circle{Radius: 5}
	fmt.Printf("Area: %.2f\n", c.Area())
	c.Scale(2)
	fmt.Printf("After scale: %.2f\n", c.Area())

	// Type declarations aren't inheritance
	type Meter float64
	type Kilometer float64
	var d Meter = 1000
	// var km Kilometer = d // compile error — different types
	_ = d
}
