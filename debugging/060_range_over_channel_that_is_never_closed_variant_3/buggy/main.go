package main

// Teaching notes:
// - Debugging lab: 060 range over channel that is never closed variant 3 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"time"
)

func main() {
	// Buffered channel: bounded queue; sends block when full and receives block when empty.
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	done := make(chan struct{})
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() {
		// Range over a channel continues until that channel is closed and drained.
		for v := range ch {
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
		fmt.Println("BUG: range waits forever because channel is not closed")
	}
}
