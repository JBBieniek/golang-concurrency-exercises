package main

// Teaching notes:
// - Debugging lab: 045 results channel never closed variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"time"
)

func main() {
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	results := make(chan int)
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { results <- 1 }()
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	done := make(chan struct{})
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() {
		// Range over a channel continues until that channel is closed and drained.
		for v := range results {
			fmt.Println(v)
		}
		// Close means no more sends. Usually the sending/owner goroutine closes the channel.
		close(done)
	}()
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case <-done:
		fmt.Println("done")
	// Timeout path: useful in tests/examples so a broken program does not hang forever.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: result channel never closed")
	}
}
