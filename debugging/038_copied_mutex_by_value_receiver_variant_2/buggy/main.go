package main

// Teaching notes:
// - Debugging lab: 038 copied mutex by value receiver variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

type Counter struct {
	// Mutex protects shared state; all access to that state must obey the same locking rule.
	mu sync.Mutex
	n  int
}

func (c Counter) Inc() { c.mu.Lock(); defer c.mu.Unlock(); c.n++ } // BUG: value receiver copies mutex and state.
func main()            { var c Counter; c.Inc(); c.Inc(); fmt.Println("BUG: still", c.n) }
