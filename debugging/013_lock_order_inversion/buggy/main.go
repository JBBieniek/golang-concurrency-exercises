package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 013: Lock order inversion
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var a, b sync.Mutex
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan struct{})
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		a.Lock()
		time.Sleep(20 * time.Millisecond)
		b.Lock()
		b.Unlock()
		a.Unlock()
		// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
		close(done)
	}()
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { b.Lock(); time.Sleep(20 * time.Millisecond); a.Lock(); a.Unlock(); b.Unlock() }()
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case <-done:
		fmt.Println("done")
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(150 * time.Millisecond):
		fmt.Println("BUG: likely lock order deadlock")
	}
}
