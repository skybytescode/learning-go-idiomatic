package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

// Anonymous struct — useful for one-off data shapes
func getCoords() struct{ X, Y float64 } {
	return struct{ X, Y float64 }{1.5, 2.5}
}

// Comparing and converting structs
type Point struct{ X, Y int }
type Point3D struct {
	X, Y int
	Z    int
}

func main() {
	// Struct literal (positional — fragile, avoid)
	p1 := Person{"Alice", 30}

	// Struct literal (named fields — idiomatic)
	p2 := Person{Name: "Bob", Age: 25}

	fmt.Println(p1, p2)

	// Zero-value struct
	var p3 Person
	fmt.Println(p3) // { 0}

	// Pointer to struct — new() or &T{}
	p4 := &Person{Name: "Carol", Age: 28}
	p4.Age++ // Go auto-dereferences
	fmt.Println(*p4)

	// Anonymous struct
	coords := getCoords()
	fmt.Println(coords.X, coords.Y)

	// Structs are comparable if all fields are comparable
	a := Point{1, 2}
	b := Point{1, 2}
	fmt.Println(a == b) // true

	// Struct embedding for composition
	type Employee struct {
		Person
		Company string
	}
	e := Employee{
		Person:  Person{Name: "Dave", Age: 35},
		Company: "Go Corp",
	}
	fmt.Println(e.Name, e.Age, e.Company) // promoted fields

	// Anonymous structs for table tests and config
	config := struct {
		Host string
		Port int
	}{Host: "localhost", Port: 8080}
	fmt.Println(config)
}
