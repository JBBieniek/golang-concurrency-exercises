package main

// Teaching notes:
// - Debugging lab: 083 using len channel for correctness variant 3 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import "fmt"

func main() {
	// Buffered channel: bounded queue; sends block when full and receives block when empty.
	ch := make(chan int, 1)
	// select waits for one ready channel case; it is the core tool for cancellation/timeouts/multiplexing.
	select {
	case ch <- 1:
		fmt.Println(<-ch)
	default:
		fmt.Println("full")
	}
}
