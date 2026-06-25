package main

import (
	"fmt"
	"sync"
	"time"
)

// WaitGroup — wait for goroutines to finish
func fanOut(nums []int) []int {
	results := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Add(1)
		go func(idx, val int) {
			defer wg.Done()
			results[idx] = val * val // each goroutine writes distinct index
		}(i, n)
	}
	wg.Wait()
	return results
}

// Backpressure — limit concurrency with buffered channel token
func withBackpressure(tasks []int, limit int) {
	token := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for _, t := range tasks {
		token <- struct{}{} // acquire
		wg.Add(1)
		go func(task int) {
			defer wg.Done()
			defer func() { <-token }() // release
			time.Sleep(time.Millisecond)
			fmt.Printf("task %d done\n", task)
		}(t)
	}
	wg.Wait()
}

// sync.Once — run exactly once
var once sync.Once
var db string

func getDB() string {
	once.Do(func() {
		db = "connected"
		fmt.Println("DB initialized")
	})
	return db
}

// Mutex for shared state
type SafeMap struct {
	mu sync.RWMutex
	m  map[string]int
}

func (s *SafeMap) Set(k string, v int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[k] = v
}

func (s *SafeMap) Get(k string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[k]
	return v, ok
}

func main() {
	results := fanOut([]int{1, 2, 3, 4, 5})
	fmt.Println(results) // [1 4 9 16 25]

	withBackpressure([]int{1, 2, 3, 4, 5, 6}, 2)

	for i := 0; i < 3; i++ {
		fmt.Println(getDB())
	}

	sm := &SafeMap{m: make(map[string]int)}
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			sm.Set(fmt.Sprintf("key%d", n), n)
		}(i)
	}
	wg.Wait()
	v, _ := sm.Get("key3")
	fmt.Println("key3:", v)
}
