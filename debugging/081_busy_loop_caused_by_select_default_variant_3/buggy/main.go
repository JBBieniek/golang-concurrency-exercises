package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int)
	count := 0
	deadline := time.After(20 * time.Millisecond)
	for {
		select {
		case <-ch:
		case <-deadline:
			fmt.Println("BUG: busy loop iterations", count)
			return
		default:
			count++
		}
	}
}
