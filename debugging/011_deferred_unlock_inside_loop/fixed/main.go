package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 011: Deferred unlock inside loop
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
	for i := 0; i < 2; i++ {
		// Lock enters the critical section that protects shared state. Keep the critical section small but complete.
		mu.Lock()
		fmt.Println(i)
		// Unlock leaves the critical section. Missing this usually deadlocks other goroutines.
		mu.Unlock()
	}
}
