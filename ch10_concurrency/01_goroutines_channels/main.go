package main

import (
	"fmt"
	"time"
)

func worker(id int, ch chan<- string) {
	time.Sleep(time.Duration(id) * 10 * time.Millisecond)
	ch <- fmt.Sprintf("worker %d done", id)
}

func main() {
	// Goroutines — lightweight threads
	ch := make(chan string, 5)

	for i := 1; i <= 5; i++ {
		go worker(i, ch)
	}

	// Read from channel 5 times
	for i := 0; i < 5; i++ {
		fmt.Println(<-ch)
	}

	// Buffered channel
	buf := make(chan int, 3)
	buf <- 1
	buf <- 2
	buf <- 3
	fmt.Println(<-buf, <-buf, <-buf)

	// for-range over closed channel
	jobs := make(chan int, 5)
	for i := 0; i < 5; i++ {
		jobs <- i
	}
	close(jobs)
	for j := range jobs {
		fmt.Print(j, " ")
	}
	fmt.Println()

	// Reading from closed channel returns zero + false
	v, ok := <-jobs
	fmt.Println(v, ok) // 0 false
}
