package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import (
	"fmt"
	"sync"
)

type Counter struct {
	// Mutex must not be copied after use. A value receiver below copies this mutex and the protected state.
	mu sync.Mutex
	n  int
}

// BUG: value receiver copies Counter, so this locks and increments only the copy, not the original.
func (c Counter) Inc() { c.mu.Lock(); defer c.mu.Unlock(); c.n++ } // BUG: value receiver copies mutex and state.
func main()            { var c Counter; c.Inc(); c.Inc(); fmt.Println("BUG: still", c.n) }
