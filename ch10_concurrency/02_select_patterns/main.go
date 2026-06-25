package main

import (
	"fmt"
	"time"
)

func main() {
	// select — choose from ready channels
	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	go func() { ch1 <- "one" }()
	go func() { ch2 <- "two" }()

	time.Sleep(time.Millisecond)
	select {
	case msg := <-ch1:
		fmt.Println("ch1:", msg)
	case msg := <-ch2:
		fmt.Println("ch2:", msg)
	}

	// Done channel pattern — cancellation
	done := make(chan struct{})
	go func() {
		time.Sleep(50 * time.Millisecond)
		close(done) // broadcast to all waiters
	}()

	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()

	count := 0
loop:
	for {
		select {
		case <-done:
			break loop
		case <-tick.C:
			count++
		}
	}
	fmt.Println("ticks before done:", count)

	// Turning off a case — nil channel blocks forever
	var nilCh chan int
	select {
	case v := <-nilCh: // never selected
		fmt.Println(v)
	default:
		fmt.Println("nil channel not selected")
	}

	// Timeout pattern
	ch3 := make(chan string)
	select {
	case msg := <-ch3:
		fmt.Println(msg)
	case <-time.After(10 * time.Millisecond):
		fmt.Println("timeout!")
	}
}
