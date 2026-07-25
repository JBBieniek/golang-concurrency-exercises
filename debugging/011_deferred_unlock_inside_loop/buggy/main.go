package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 011: Deferred unlock inside loop
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	var mu sync.Mutex
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan struct{})
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		for i := 0; i < 2; i++ {
			// Lock enters the critical section that protects shared state. Keep the critical section small but complete.
			mu.Lock()
			// Defer Unlock so the mutex is released even if the function returns early.
			defer mu.Unlock() // BUG: unlock delayed until function return, second iteration blocks.
			fmt.Println(i)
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
		fmt.Println("BUG: deadlock due to defer in loop")
	}
}
