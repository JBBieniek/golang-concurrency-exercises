package main

// Teaching notes:
// - Debugging lab: 093 concurrent map writes variant 4 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	m := map[int]int{}
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		i := i
		// Register work before launching the goroutine; Add inside a goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
		go func() { defer wg.Done(); m[i] = i }()
	}
	// Wait blocks until the WaitGroup counter reaches zero.
	wg.Wait()
	fmt.Println("BUG: concurrent map writes may panic or race", len(m))
}
