package main

// Teaching notes:
// - Debugging lab: 063 multiple goroutines close same channel variant 3 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("BUG: panic recovered:", r)
		}
	}()
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	ch := make(chan int)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		// Register work before launching the goroutine; Add inside a goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
		go func() { defer wg.Done(); close(ch) }()
	}
	// Wait blocks until the WaitGroup counter reaches zero.
	wg.Wait()
}
