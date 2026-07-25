package main

// Teaching notes:
// - Debugging lab: 056 shared slice append race variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	out := []int{}
	// Mutex protects shared state; all access to that state must obey the same locking rule.
	var mu sync.Mutex
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		i := i
		// Register work before launching the goroutine; Add inside a goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
		go func() { defer wg.Done(); mu.Lock(); out = append(out, i); mu.Unlock() }()
	}
	// Wait blocks until the WaitGroup counter reaches zero.
	wg.Wait()
	fmt.Println(len(out))
}
