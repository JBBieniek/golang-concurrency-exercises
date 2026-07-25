package main

// Teaching notes:
// - Debugging lab: 034 receiver closes producer owned channel variant 2 (buggy).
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
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { close(ch) }() // BUG: receiver/non-owner closes producer channel.
	ch <- 1
}
