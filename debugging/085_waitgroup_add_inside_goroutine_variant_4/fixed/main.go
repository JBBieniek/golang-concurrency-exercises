package main

// Teaching notes:
// - Debugging lab: 085 waitgroup add inside goroutine variant 4 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		// Register work before launching the goroutine; Add inside a goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
		go func(i int) {
			// Defer Done so every return path decrements the WaitGroup.
			defer wg.Done()
			time.Sleep(20 * time.Millisecond)
			fmt.Println("worker", i)
		}(i)
	}
	// Wait blocks until the WaitGroup counter reaches zero.
	wg.Wait()
	fmt.Println("all workers finished")
}
