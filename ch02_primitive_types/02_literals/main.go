package main

import "fmt"

func main() {
	// Integer literals
	dec := 1_234_567       // underscores for readability (Go 1.13+)
	hex := 0xFF
	oct := 0o777
	bin := 0b1010_1100

	fmt.Println(dec, hex, oct, bin)

	// Floating-point literals
	pi := 3.14
	sci := 6.03e23
	fmt.Println(pi, sci)

	// Rune literals
	r := 'a'
	fmt.Printf("rune: %c %d\n", r, r)

	// String literals
	s := "Hello, 世界" // unicode escape
	raw := `raw string
with newlines
and "quotes"`
	fmt.Println(s)
	fmt.Println(raw)

	// Booleans
	t, fa := true, false
	fmt.Println(t, fa)

	// Imaginary literals
	c := 3 + 4i
	fmt.Println(c)
}
