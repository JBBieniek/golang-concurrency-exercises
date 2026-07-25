package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import "fmt"

func main() {
	// Buffered channel contains finite data and will be closed by the producer/owner.
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	// Close is what lets the range loop below terminate after draining values.
	close(ch)
	// Range stops only when the channel is closed and drained.
	for v := range ch {
		fmt.Println(v)
	}
}
