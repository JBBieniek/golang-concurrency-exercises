package main

// Teaching notes:
// - Debugging lab: 048 semaphore token leak variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"time"
)

func main() {
	// Buffered channel: bounded queue; sends block when full and receives block when empty.
	sem := make(chan struct{}, 1)
	sem <- struct{}{} // BUG: acquired but never released.
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case sem <- struct{}{}:
		fmt.Println("acquired")
	// Timeout path: useful in tests/examples so a broken program does not hang forever.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: semaphore token leaked")
	}
}
