package main

// Teaching notes:
// - Implementation lab: Lab 091: Lifecycle wait for launched goroutines
// - Concepts: sync.WaitGroup, lifecycle, fan-out.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		i := i
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() {
			// Defer Done so the WaitGroup is decremented on every return path from this goroutine.
			defer wg.Done()
			fmt.Println("worker", i)
		}()
	}
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
	fmt.Println("all workers finished")
}
