package main

// Teaching notes:
// - Debugging lab: 080 panic path skips waitgroup done variant 3 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	// Register work before launching the goroutine; Add inside a goroutine can race with Wait.
	wg.Add(1)
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() {
		defer func() { recover() }() // BUG: recover without Done keeps Wait blocked.
		panic("boom")
	}()
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	done := make(chan struct{})
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { wg.Wait(); close(done) }()
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case <-done:
		fmt.Println("done")
	// Timeout path: useful in tests/examples so a broken program does not hang forever.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: panic path skipped wg.Done")
	}
}
