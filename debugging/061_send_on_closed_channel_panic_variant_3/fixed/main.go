package main

// Teaching notes:
// - Debugging lab: 061 send on closed channel panic variant 3 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import "fmt"

func main() {
	// Buffered channel: bounded queue; sends block when full and receives block when empty.
	ch := make(chan int, 1)
	ch <- 1
	// Close means no more sends. Usually the sending/owner goroutine closes the channel.
	close(ch)
	// Range over a channel continues until that channel is closed and drained.
	for v := range ch {
		fmt.Println(v)
	}
}
