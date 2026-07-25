package main

// Teaching notes:
// - Debugging lab: 052 panic path skips waitgroup done variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	// Register work before launching the goroutine; Add inside a goroutine can race with Wait.
	wg.Add(1)
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() {
		// Defer Done so every return path decrements the WaitGroup.
		defer wg.Done()
		defer func() { recover() }()
		panic("boom")
	}()
	// Wait blocks until the WaitGroup counter reaches zero.
	wg.Wait()
	fmt.Println("done")
}
