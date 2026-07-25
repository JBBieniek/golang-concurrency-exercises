package main

// Teaching notes:
// - Debugging lab: 097 lock order inversion variant 4 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var a, b sync.Mutex
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	done := make(chan struct{})
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() {
		a.Lock()
		time.Sleep(20 * time.Millisecond)
		b.Lock()
		b.Unlock()
		a.Unlock()
		// Close means no more sends. Usually the sending/owner goroutine closes the channel.
		close(done)
	}()
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { b.Lock(); time.Sleep(20 * time.Millisecond); a.Lock(); a.Unlock(); b.Unlock() }()
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case <-done:
		fmt.Println("done")
	// Timeout path: useful in tests/examples so a broken program does not hang forever.
	case <-time.After(150 * time.Millisecond):
		fmt.Println("BUG: likely lock order deadlock")
	}
}
