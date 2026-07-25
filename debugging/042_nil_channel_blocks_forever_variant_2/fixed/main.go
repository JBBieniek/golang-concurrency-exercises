package main

// Teaching notes:
// - Debugging lab: 042 nil channel blocks forever variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import "fmt"

func main() {
	// Buffered channel: bounded queue; sends block when full and receives block when empty.
	ch := make(chan int, 1)
	ch <- 1
	fmt.Println(<-ch)
}
