package main

// Teaching notes:
// - Debugging lab: 040 rwmutex upgrade deadlock variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	// RWMutex allows many readers or one writer; do not mutate under RLock.
	var mu sync.RWMutex
	// Acquire read lock; multiple readers can hold it unless a writer is active/waiting.
	mu.RLock()
	// Release read lock.
	mu.RUnlock()
	// Enter critical section protected by the mutex.
	mu.Lock()
	fmt.Println("write under full Lock")
	// Leave critical section; forgetting this can deadlock other goroutines.
	mu.Unlock()
}
