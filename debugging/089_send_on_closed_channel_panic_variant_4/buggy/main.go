package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import "fmt"

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("BUG: panic recovered:", r)
		}
	}()
	// Channel is created open, but the next line closes it before any send.
	ch := make(chan int)
	// After close, no goroutine may send on this channel.
	close(ch)
	// BUG: sending after close always panics.
	ch <- 1 // BUG: send on closed channel panics.
}
