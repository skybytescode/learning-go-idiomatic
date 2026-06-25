package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Always clean up goroutines — use context for cancellation

func worker(ctx context.Context, id int, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("worker %d stopped: %v\n", id, ctx.Err())
			return
		case <-time.After(20 * time.Millisecond):
			fmt.Printf("worker %d tick\n", id)
		}
	}
}

func processWithTimeout(ctx context.Context, data []int) ([]int, error) {
	results := make([]int, 0, len(data))
	for _, n := range data {
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		default:
			results = append(results, n*2)
			time.Sleep(5 * time.Millisecond) // simulate work
		}
	}
	return results, nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()

	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(ctx, i, &wg)
	}
	wg.Wait()

	// Process with timeout
	ctx2, cancel2 := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel2()
	results, err := processWithTimeout(ctx2, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})
	fmt.Printf("processed %d items, err: %v\n", len(results), err)
}
