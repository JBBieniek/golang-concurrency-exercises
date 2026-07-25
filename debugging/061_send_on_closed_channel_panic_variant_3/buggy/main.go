package main

// Teaching notes:
// - Debugging lab: 061 send on closed channel panic variant 3 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import "fmt"

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("BUG: panic recovered:", r)
		}
	}()
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	ch := make(chan int)
	// Close means no more sends. Usually the sending/owner goroutine closes the channel.
	close(ch)
	ch <- 1 // BUG: send on closed channel panics.
}
