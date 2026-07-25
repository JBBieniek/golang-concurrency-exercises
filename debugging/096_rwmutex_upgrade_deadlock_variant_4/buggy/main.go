package main

// Teaching notes:
// - Debugging lab: 096 rwmutex upgrade deadlock variant 4 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// RWMutex allows many readers or one writer; do not mutate under RLock.
	var mu sync.RWMutex
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	done := make(chan struct{})
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() {
		// Acquire read lock; multiple readers can hold it unless a writer is active/waiting.
		mu.RLock()
		defer mu.RUnlock()
		// Enter critical section protected by the mutex.
		mu.Lock() // BUG: trying to upgrade while holding RLock deadlocks.
		// Ensure the mutex is released on every return path.
		defer mu.Unlock()
		// Close means no more sends. Usually the sending/owner goroutine closes the channel.
		close(done)
	}()
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case <-done:
		fmt.Println("done")
	// Timeout path: useful in tests/examples so a broken program does not hang forever.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: RWMutex upgrade deadlock")
	}
}
