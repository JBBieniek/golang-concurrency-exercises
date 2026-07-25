package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 024: Panic path skips WaitGroup Done
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
	wg.Add(1)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer Done so the WaitGroup is decremented on every return path from this goroutine.
		defer wg.Done()
		defer func() { recover() }()
		panic("boom")
	}()
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
	fmt.Println("done")
}
