package main

// Teaching notes:
// - Debugging lab: 051 sync cond wait without predicate loop variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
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
	// Enter critical section protected by the mutex.
	mu.Lock()
	// Signal wakes one goroutine waiting on this condition.
	cond.Signal()
	if !ready {
		// Cond.Wait atomically unlocks, sleeps, then re-locks; always call it in a loop checking the condition.
		cond.Wait()
	} // BUG: Wait must be in a loop checking predicate; also signal before wait lost.
	// Leave critical section; forgetting this can deadlock other goroutines.
	mu.Unlock()
	fmt.Println("unreachable")
}
