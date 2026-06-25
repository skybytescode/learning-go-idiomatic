package main

import (
	"fmt"
	"time"
)

func main() {
	// time.Time — always use time.Time, not int64 timestamps
	now := time.Now()
	fmt.Println(now)
	fmt.Println(now.Format(time.RFC3339))
	fmt.Println(now.Format("2006-01-02 15:04:05")) // Go reference time

	// Parsing
	t, err := time.Parse("2006-01-02", "2024-03-15")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(t.Year(), t.Month(), t.Day())

	// Duration
	d := 2*time.Hour + 30*time.Minute + 15*time.Second
	fmt.Println(d)
	fmt.Println(d.Hours(), d.Minutes(), d.Seconds())

	// Arithmetic
	tomorrow := now.Add(24 * time.Hour)
	fmt.Println(now.Before(tomorrow))
	fmt.Println(tomorrow.Sub(now))

	// Monotonic time (used for elapsed time measurement)
	start := time.Now()
	time.Sleep(time.Millisecond)
	elapsed := time.Since(start)
	fmt.Println("elapsed:", elapsed)

	// Timers and Tickers
	timer := time.NewTimer(50 * time.Millisecond)
	<-timer.C
	fmt.Println("timer fired")

	ticker := time.NewTicker(10 * time.Millisecond)
	count := 0
	for range ticker.C {
		count++
		if count >= 3 {
			ticker.Stop()
			break
		}
	}
	fmt.Println("ticked", count, "times")
}
