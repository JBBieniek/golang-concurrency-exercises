package main

// Teaching notes:
// - Debugging lab: 039 deferred unlock inside loop variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// Mutex protects shared state; all access to that state must obey the same locking rule.
	var mu sync.Mutex
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	done := make(chan struct{})
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() {
		for i := 0; i < 2; i++ {
			// Enter critical section protected by the mutex.
			mu.Lock()
			// Ensure the mutex is released on every return path.
			defer mu.Unlock() // BUG: unlock delayed until function return, second iteration blocks.
			fmt.Println(i)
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
		fmt.Println("BUG: deadlock due to defer in loop")
	}
}
