package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 025: Busy loop caused by select default
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	ch := make(chan int)
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case <-ch:
		fmt.Println("received")
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(20 * time.Millisecond):
		fmt.Println("no busy spin")
	}
}
