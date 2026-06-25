// goto — Yes, goto exists in Go. Use rarely.
// Bodner: goto is useful for breaking out of deeply nested loops
// to a cleanup section (though defer is usually better).
package main

import "fmt"

func main() {
	i := 0
loop:
	if i < 5 {
		fmt.Println(i)
		i++
		goto loop
	}

	// More practical: error cleanup pattern
	if err := doWork(); err != nil {
		goto cleanup
	}
	fmt.Println("work done")
cleanup:
	fmt.Println("cleanup")
}

func doWork() error {
	return nil
}
