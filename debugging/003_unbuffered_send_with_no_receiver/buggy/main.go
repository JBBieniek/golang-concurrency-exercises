package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 003: Unbuffered send with no receiver
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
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
	case ch <- 1:
		fmt.Println("sent")
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: send blocked because no receiver")
	}
}
