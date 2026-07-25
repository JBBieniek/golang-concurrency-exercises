package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 020: Semaphore token leak
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	sem := make(chan struct{}, 1)
	sem <- struct{}{} // BUG: acquired but never released.
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case sem <- struct{}{}:
		fmt.Println("acquired")
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: semaphore token leaked")
	}
}
