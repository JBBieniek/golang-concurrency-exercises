package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 021: Atomic and non-atomic mixed access
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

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
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() { defer wg.Done(); atomic.AddInt64(&n, 1) }()
	}
	n++ // BUG: non-atomic access mixed with atomic access. Run with -race.
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
	fmt.Println(n)
}
