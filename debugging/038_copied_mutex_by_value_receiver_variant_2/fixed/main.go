package main

// Teaching notes:
// - Debugging lab: 038 copied mutex by value receiver variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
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

func (c *Counter) Inc() { c.mu.Lock(); defer c.mu.Unlock(); c.n++ }
func main()             { var c Counter; c.Inc(); c.Inc(); fmt.Println(c.n) }
