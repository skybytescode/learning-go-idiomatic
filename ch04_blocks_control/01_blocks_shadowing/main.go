package main

import "fmt"

func main() {
	// Blocks: universe, package, file, function, inner
	x := 10
	fmt.Println(x) // outer x

	{
		// Inner block — x is accessible but shadowed if re-declared
		x := 20 // NEW x, shadows outer
		fmt.Println(x) // 20
	}
	fmt.Println(x) // 10 — outer x unchanged

	// Shadowing with :=  — common gotcha
	if x := 50; x > 0 { // x declared in if scope
		fmt.Println("inner x:", x) // 50
	}
	fmt.Println("outer x:", x) // 10

	// Shadowing imports — valid but confusing (avoid)
	// fmt := "shadow" // would shadow fmt package

	// Shadow in switch
	switch x := x * 2; {
	case x > 15:
		fmt.Println("doubled x is big:", x)
	default:
		fmt.Println("doubled x:", x)
	}
}
