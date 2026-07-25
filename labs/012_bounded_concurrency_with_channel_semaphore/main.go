package main

// Teaching notes:
// - Implementation lab: Lab 012: Bounded concurrency with channel semaphore
// - Concepts: bounded concurrency, buffered channel semaphore.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	limit := make(chan struct{}, 3)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup

	for i := 1; i <= 10; i++ {
		i := i
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() {
			// Defer Done so the WaitGroup is decremented on every return path from this goroutine.
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			fmt.Println("start", i)
			time.Sleep(50 * time.Millisecond)
			fmt.Println("done", i)
		}()
	}
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
}
