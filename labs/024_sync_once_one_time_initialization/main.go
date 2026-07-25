package main

// Teaching notes:
// - Implementation lab: Lab 024: sync.Once one-time initialization
// - Concepts: sync.Once, one-time initialization.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

// Once guarantees one-time initialization even when many goroutines call it concurrently.
var once sync.Once
var config string

func load() { fmt.Println("loading once"); config = "ready" }

func main() {
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() { defer wg.Done(); once.Do(load) }()
	}
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
	fmt.Println(config)
}
