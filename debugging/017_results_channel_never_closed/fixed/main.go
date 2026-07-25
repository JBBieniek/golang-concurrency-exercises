package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 017: Results channel never closed
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	results := make(chan int)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { defer close(results); results <- 1 }()
	// Range over a channel receives values until the channel is closed and drained.
	for v := range results {
		fmt.Println(v)
	}
}
