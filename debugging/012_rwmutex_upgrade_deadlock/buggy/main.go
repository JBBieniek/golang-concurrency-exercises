package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 012: RWMutex upgrade deadlock
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// RWMutex allows many readers or one writer. Use it only when read-heavy access actually benefits from it.
	var mu sync.RWMutex
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan struct{})
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// RLock allows concurrent readers but excludes writers. Do not mutate protected state while holding only RLock.
		mu.RLock()
		defer mu.RUnlock()
		// Lock enters the critical section that protects shared state. Keep the critical section small but complete.
		mu.Lock() // BUG: trying to upgrade while holding RLock deadlocks.
		// Defer Unlock so the mutex is released even if the function returns early.
		defer mu.Unlock()
		// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
		close(done)
	}()
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case <-done:
		fmt.Println("done")
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: RWMutex upgrade deadlock")
	}
}
