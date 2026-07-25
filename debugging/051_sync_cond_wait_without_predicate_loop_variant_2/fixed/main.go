package main

// Teaching notes:
// - Debugging lab: 051 sync cond wait without predicate loop variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	// Mutex protects shared state; all access to that state must obey the same locking rule.
	var mu sync.Mutex
	// Condition variable: goroutines wait for a predicate over shared state.
	cond := sync.NewCond(&mu)
	ready := false
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { mu.Lock(); ready = true; cond.Signal(); mu.Unlock() }()
	// Enter critical section protected by the mutex.
	mu.Lock()
	for !ready {
		// Cond.Wait atomically unlocks, sleeps, then re-locks; always call it in a loop checking the condition.
		cond.Wait()
	}
	// Leave critical section; forgetting this can deadlock other goroutines.
	mu.Unlock()
	fmt.Println("ready")
}
