package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 024: Panic path skips WaitGroup Done
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
	wg.Add(1)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		defer func() { recover() }() // BUG: recover without Done keeps Wait blocked.
		panic("boom")
	}()
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan struct{})
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { wg.Wait(); close(done) }()
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case <-done:
		fmt.Println("done")
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: panic path skipped wg.Done")
	}
}
