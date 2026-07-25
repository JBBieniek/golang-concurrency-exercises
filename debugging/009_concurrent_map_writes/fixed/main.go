package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 009: Concurrent map writes
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	m := map[int]int{}
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	var mu sync.Mutex
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		i := i
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() { defer wg.Done(); mu.Lock(); m[i] = i; mu.Unlock() }()
	}
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
	fmt.Println(len(m))
}
