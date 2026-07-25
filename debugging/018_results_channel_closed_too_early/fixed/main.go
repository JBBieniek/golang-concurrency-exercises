package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 018: Results channel closed too early
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	results := make(chan int)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
	wg.Add(1)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { defer wg.Done(); results <- 1 }()
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { wg.Wait(); close(results) }()
	// Range over a channel receives values until the channel is closed and drained.
	for v := range results {
		fmt.Println(v)
	}
}
