package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import "fmt"

func main() {
	// Buffered channel lets this example send once before closing without needing another goroutine.
	ch := make(chan int, 1)
	// Send happens before close, so there is no send-on-closed-channel panic.
	ch <- 1
	// Close after all sends are complete. Receivers can still drain buffered values.
	close(ch)
	for v := range ch {
		fmt.Println(v)
	}
}
