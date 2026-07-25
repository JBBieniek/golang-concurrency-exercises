package main

// Teaching notes:
// - Debugging lab: 083 using len channel for correctness variant 3 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import "fmt"

func main() {
	// Buffered channel: bounded queue; sends block when full and receives block when empty.
	ch := make(chan int, 1)
	if len(ch) == 0 { // BUG: not reliable synchronization in concurrent programs.
		ch <- 1
	}
	fmt.Println(<-ch)
}
