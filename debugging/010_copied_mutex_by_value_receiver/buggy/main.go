package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 010: Copied mutex by value receiver
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Counter struct {
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	mu sync.Mutex
	n  int
}

func (c Counter) Inc() { c.mu.Lock(); defer c.mu.Unlock(); c.n++ } // BUG: value receiver copies mutex and state.
func main()            { var c Counter; c.Inc(); c.Inc(); fmt.Println("BUG: still", c.n) }
