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
	// Buffered channel has finite values, but no one closes it in this buggy version.
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	done := make(chan struct{})
	go func() {
		// BUG: range waits for channel close. After values are drained, this loop blocks forever.
		for v := range ch {
			fmt.Println(v)
		}
		close(done)
	}()
	select {
	// This would run only if the range loop ended, which requires closing ch.
	case <-done:
		fmt.Println("done")
	// Timeout proves the goroutine is stuck waiting for more values or close(ch).
	case <-time.After(100 * time.Millisecond):
		fmt.Println("BUG: range waits forever because channel is not closed")
	}
}
