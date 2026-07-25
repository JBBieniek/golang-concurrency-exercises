package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 021: Atomic and non-atomic mixed access
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	// Atomic operation: safe for simple counters/flags without a mutex, but avoid building clever protocols casually.
	var n atomic.Int64
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() { defer wg.Done(); n.Add(1) }()
	}
	n.Add(1)
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
	// sync.Map is a specialized concurrent map. For most typed state, map+mutex is clearer.
	fmt.Println(n.Load())
}
