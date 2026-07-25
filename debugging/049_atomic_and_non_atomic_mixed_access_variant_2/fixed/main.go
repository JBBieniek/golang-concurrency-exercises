package main

// Teaching notes:
// - Debugging lab: 049 atomic and non atomic mixed access variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	// Atomic operation: safe for simple counters/flags; avoid clever protocols unless required.
	var n atomic.Int64
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		// Register work before launching the goroutine; Add inside a goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
		go func() { defer wg.Done(); n.Add(1) }()
	}
	n.Add(1)
	// Wait blocks until the WaitGroup counter reaches zero.
	wg.Wait()
	fmt.Println(n.Load())
}
