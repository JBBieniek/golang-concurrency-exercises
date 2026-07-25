package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 001: WaitGroup Add inside goroutine
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func(i int) {
			// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
			wg.Add(1) // BUG: Add races with Wait; Wait can return too early.
			// Defer Done so the WaitGroup is decremented on every return path from this goroutine.
			defer wg.Done()
			time.Sleep(20 * time.Millisecond)
			fmt.Println("worker", i)
		}(i)
	}
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
	fmt.Println("main may finish too early")
}
