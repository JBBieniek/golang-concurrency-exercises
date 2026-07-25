package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 023: sync.Cond wait without predicate loop
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	var mu sync.Mutex
	// Cond lets goroutines wait for a condition on shared state. Wait must be used with the associated lock held.
	cond := sync.NewCond(&mu)
	ready := false
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { mu.Lock(); ready = true; cond.Signal(); mu.Unlock() }()
	// Lock enters the critical section that protects shared state. Keep the critical section small but complete.
	mu.Lock()
	for !ready {
		// Condition-variable wait: it atomically unlocks, sleeps, then re-locks before returning. Always check the condition in a loop.
		cond.Wait()
	}
	// Unlock leaves the critical section. Missing this usually deadlocks other goroutines.
	mu.Unlock()
	fmt.Println("ready")
}
