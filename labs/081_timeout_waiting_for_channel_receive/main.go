package main

// Teaching notes:
// - Implementation lab: Lab 081: Timeout waiting for channel receive
// - Concepts: select, timeout, time.After.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	result := make(chan string)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		time.Sleep(200 * time.Millisecond)
		result <- "done"
	}()

	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case v := <-result:
		fmt.Println(v)
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("timeout")
	}
}
