package main

// Teaching notes:
// - Debugging lab: 077 atomic and non atomic mixed access variant 3 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var n int64
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		// Register work before launching the goroutine; Add inside a goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
		go func() { defer wg.Done(); atomic.AddInt64(&n, 1) }()
	}
	n++ // BUG: non-atomic access mixed with atomic access. Run with -race.
	// Wait blocks until the WaitGroup counter reaches zero.
	wg.Wait()
	fmt.Println(n)
}
