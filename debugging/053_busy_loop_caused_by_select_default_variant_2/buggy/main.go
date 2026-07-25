package main

// Teaching notes:
// - Debugging lab: 053 busy loop caused by select default variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"time"
)

func main() {
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	ch := make(chan int)
	count := 0
	deadline := time.After(20 * time.Millisecond)
	for {
		// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
		select {
		case <-ch:
		case <-deadline:
			fmt.Println("BUG: busy loop iterations", count)
			return
		default:
			count++
		}
	}
}
