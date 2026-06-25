// When to Use Mutexes Instead of Channels
// Channels: passing data between goroutines, signaling
// Mutex: protecting shared state accessed from multiple goroutines
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Good channel use: pipeline
func generator(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

// Good mutex use: shared score board
type ScoreBoard struct {
	mu     sync.Mutex
	scores map[string]int
}

func (s *ScoreBoard) Add(player string, points int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scores[player] += points
}

func (s *ScoreBoard) Total(player string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.scores[player]
}

// Atomic for simple counters
var hitCount atomic.Int64

func main() {
	// Pipeline using channels
	c := generator(2, 3, 4)
	out := square(c)
	for v := range out {
		fmt.Print(v, " ")
	}
	fmt.Println()

	// Shared state with mutex
	board := &ScoreBoard{scores: make(map[string]int)}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			board.Add("Alice", n)
		}(i)
	}
	wg.Wait()
	fmt.Println("Alice total:", board.Total("Alice"))

	// Atomic counter
	for i := 0; i < 100; i++ {
		go hitCount.Add(1)
	}
	fmt.Println("hits:", hitCount.Load())
}
