package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 004: Range over channel that is never closed
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan struct{})
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Range over a channel receives values until the channel is closed and drained.
		for v := range ch {
			fmt.Println(v)
		}
		// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
		close(done)
	}()
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case <-done:
		fmt.Println("done")
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: range waits forever because channel is not closed")
	}
}
