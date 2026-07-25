package main

// Teaching notes:
// - Debugging lab: 095 deferred unlock inside loop variant 4 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	// Mutex protects shared state; all access to that state must obey the same locking rule.
	var mu sync.Mutex
	for i := 0; i < 2; i++ {
		// Enter critical section protected by the mutex.
		mu.Lock()
		fmt.Println(i)
		// Leave critical section; forgetting this can deadlock other goroutines.
		mu.Unlock()
	}
}
