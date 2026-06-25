package main

import (
	"context"
	"fmt"
	"time"
)

// Context passes cancellation signals, deadlines, and request-scoped values.
// ALWAYS pass ctx as the first parameter.

func doWork(ctx context.Context, name string) error {
	select {
	case <-time.After(100 * time.Millisecond):
		fmt.Println(name, "completed")
		return nil
	case <-ctx.Done():
		fmt.Println(name, "cancelled:", ctx.Err())
		return ctx.Err()
	}
}

func main() {
	// context.Background() — root context, never cancelled
	ctx := context.Background()

	// WithCancel — manual cancellation
	cancelCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel() // cancel after 50ms
	}()

	_ = doWork(cancelCtx, "task1")

	// WithTimeout — auto-cancels after duration
	timeoutCtx, cancel2 := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel2()
	_ = doWork(timeoutCtx, "task2")

	// WithDeadline — absolute time
	deadline := time.Now().Add(200 * time.Millisecond)
	deadlineCtx, cancel3 := context.WithDeadline(ctx, deadline)
	defer cancel3()
	_ = doWork(deadlineCtx, "task3")

	fmt.Println("done")
}
