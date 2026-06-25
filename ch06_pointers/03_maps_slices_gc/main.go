// The difference between maps and slices re: pointers.
// Reducing garbage collector workload.
package main

import "fmt"

func main() {
	// Maps always act like pointers — passed by reference
	m1 := map[string]int{"a": 1}
	m2 := m1
	m2["b"] = 2
	fmt.Println(m1) // map[a:1 b:2] — m1 is affected

	// Slices: header is a value (ptr+len+cap), content shared
	s1 := []int{1, 2, 3}
	s2 := s1        // copies header, shares array
	s2[0] = 99
	fmt.Println(s1) // [99 2 3] — content shared

	s2 = append(s2, 4) // new backing array
	s2[0] = 1
	fmt.Println(s1)    // [99 2 3] — s1 unaffected after append

	// Slices as buffers — reuse to reduce GC pressure
	buf := make([]byte, 0, 4096)
	for i := 0; i < 3; i++ {
		buf = buf[:0] // reset len, keep capacity
		for j := 0; j < 10; j++ {
			buf = append(buf, byte(j))
		}
		fmt.Printf("round %d: %v\n", i, buf[:3])
	}
}
