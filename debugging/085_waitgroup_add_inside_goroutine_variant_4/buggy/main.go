package main

// Teaching notes:
// - Debugging lab: 085 waitgroup add inside goroutine variant 4 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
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
		// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
		go func(i int) {
			// Register work before launching the goroutine; Add inside a goroutine can race with Wait.
			wg.Add(1) // BUG: Add races with Wait; Wait can return too early.
			// Defer Done so every return path decrements the WaitGroup.
			defer wg.Done()
			time.Sleep(20 * time.Millisecond)
			fmt.Println("worker", i)
		}(i)
	}
	// Wait blocks until the WaitGroup counter reaches zero.
	wg.Wait()
	fmt.Println("main may finish too early")
}
