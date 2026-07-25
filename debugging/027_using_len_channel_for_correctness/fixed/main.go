package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 027: Using len(channel) for correctness
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	ch := make(chan int, 1)
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case ch <- 1:
		fmt.Println(<-ch)
	default:
		fmt.Println("full")
	}
}
