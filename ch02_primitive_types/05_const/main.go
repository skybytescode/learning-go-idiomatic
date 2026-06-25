package main

import "fmt"

// Typed constant
const TypedMax int = 100

// Untyped constants — more flexible
const UntypedPi = 3.14159

// iota for enumerations
type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

func (d Weekday) String() string {
	names := [...]string{"Sunday","Monday","Tuesday","Wednesday","Thursday","Friday","Saturday"}
	if d < Sunday || d > Saturday {
		return "Unknown"
	}
	return names[d]
}

// iota with expressions
type ByteSize float64

const (
	_           = iota // ignore first value
	KB ByteSize = 1 << (10 * iota)
	MB
	GB
	TB
)

func main() {
	fmt.Println(Sunday, Monday, Saturday) // 0 1 6
	fmt.Println(Wednesday)               // Wednesday (via Stringer)

	fmt.Printf("KB=%.0f MB=%.0f GB=%.0f\n", float64(KB), float64(MB), float64(GB))

	// Untyped constants used across types
	const x = 10
	var i int = x
	var f float64 = x
	var c complex128 = x
	fmt.Println(i, f, c)

	// Constants can't be unused — unlike variables
	const unused = "ok to declare without using in Go"
	_ = unused
}
