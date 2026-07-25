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
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() { c.mu.Lock(); defer c.mu.Unlock(); c.n++ }
func main()             { var c Counter; c.Inc(); c.Inc(); fmt.Println(c.n) }
