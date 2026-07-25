package main

// Teaching notes:
// - Debugging lab: 087 unbuffered send with no receiver variant 4 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"time"
)

func main() {
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	ch := make(chan int)
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case ch <- 1:
		fmt.Println("sent")
	// Timeout path: useful in tests/examples so a broken program does not hang forever.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: send blocked because no receiver")
	}
}
