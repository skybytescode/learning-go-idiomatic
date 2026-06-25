package main

import "fmt"

func main() {
	// 1. Complete for (C-style)
	for i := 0; i < 5; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// 2. Condition-only (while equivalent)
	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println(n)

	// 3. Infinite loop
	count := 0
	for {
		if count >= 3 {
			break
		}
		count++
	}
	fmt.Println("count:", count)

	// 4. for-range — idiomatic iteration
	fruits := []string{"apple", "banana", "cherry"}
	for i, v := range fruits {
		fmt.Printf("%d: %s\n", i, v)
	}

	// Range over map
	m := map[string]int{"a": 1, "b": 2}
	for k, v := range m {
		fmt.Printf("%s=%d\n", k, v)
	}

	// Range over string gives runes
	for i, r := range "hello" {
		fmt.Printf("%d: %c\n", i, r)
	}

	// Range over channel
	ch := make(chan int, 3)
	ch <- 1; ch <- 2; ch <- 3
	close(ch)
	for v := range ch {
		fmt.Print(v, " ")
	}
	fmt.Println()

	// break and continue
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue
		}
		if i > 7 {
			break
		}
		fmt.Print(i, " ")
	}
	fmt.Println()

	// Labeled break — exit outer loop from inner
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i+j == 3 {
				break outer
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
	}
	fmt.Println()
}
