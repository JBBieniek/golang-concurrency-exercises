package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 012: RWMutex upgrade deadlock
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	// RWMutex allows many readers or one writer. Use it only when read-heavy access actually benefits from it.
	var mu sync.RWMutex
	// RLock allows concurrent readers but excludes writers. Do not mutate protected state while holding only RLock.
	mu.RLock()
	// Release the read lock so writers/readers waiting behind it can proceed.
	mu.RUnlock()
	// Lock enters the critical section that protects shared state. Keep the critical section small but complete.
	mu.Lock()
	fmt.Println("write under full Lock")
	// Unlock leaves the critical section. Missing this usually deadlocks other goroutines.
	mu.Unlock()
}
